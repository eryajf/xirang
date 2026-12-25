package system

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/eryajf/xirang/public/common"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	transactionContextKey = "adminTransaction"
	rollbackContextKey    = "adminRollbackActions"
	postCommitContextKey  = "adminPostCommitActions"
)

func (a *App) dbFor(c *gin.Context) *gorm.DB {
	if value, exists := c.Get(transactionContextKey); exists {
		if tx, ok := value.(*gorm.DB); ok {
			return tx
		}
	}
	return a.db
}

// registerRollback keeps non-database side effects, such as a newly written
// file, aligned with the surrounding request transaction.
func registerRollback(c *gin.Context, action func()) {
	actions, _ := c.Get(rollbackContextKey)
	registered, _ := actions.([]func())
	c.Set(rollbackContextKey, append(registered, action))
}

func runRollbackActions(c *gin.Context) {
	actions, _ := c.Get(rollbackContextKey)
	registered, _ := actions.([]func())
	for index := len(registered) - 1; index >= 0; index-- {
		func(action func()) {
			defer func() { _ = recover() }()
			action()
		}(registered[index])
	}
	c.Set(rollbackContextKey, []func(){})
}

// registerPostCommit defers destructive non-database side effects, such as
// removing a deleted file from disk, until after the transaction commits.
func registerPostCommit(c *gin.Context, action func()) {
	actions, _ := c.Get(postCommitContextKey)
	registered, _ := actions.([]func())
	c.Set(postCommitContextKey, append(registered, action))
}

func runPostCommitActions(c *gin.Context) {
	actions, _ := c.Get(postCommitContextKey)
	registered, _ := actions.([]func())
	for _, action := range registered {
		func(fn func()) {
			defer func() { _ = recover() }()
			fn()
		}(action)
	}
	c.Set(postCommitContextKey, []func(){})
}

func isMutation(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

// isHeavyNonTxMutation identifies endpoints whose dominant cost is CPU-bound
// password hashing or disk I/O (Argon2id / multipart upload). Running them
// outside the request-wide DB transaction and SQLite write lock prevents slow
// logins or large uploads from blocking unrelated requests.
func isHeavyNonTxMutation(code string) bool {
	switch code {
	case "auth.login", "auth.register", "file.upload", "settings.asset.upload":
		return true
	default:
		return false
	}
}

func (a *App) isSQLite() bool {
	driver := strings.ToLower(a.cfg.DatabaseDriver)
	return driver == "sqlite" || driver == "sqlite3"
}

// transactionAndAudit is the commit and audit boundary for API requests.
// Read requests never take locks or buffer responses (preserving streaming
// downloads) and only write audit records when AUDIT_READ_OPERATIONS is enabled.
func (a *App) transactionAndAudit(meta RouteMeta) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		mutation := isMutation(c.Request.Method)
		if !mutation {
			c.Next()
			if a.cfg.AuditReadOperations {
				logEntry := a.operationLogFromContext(c, meta, started)
				if err := a.db.Create(&logEntry).Error; err != nil {
					log.Printf("[audit] failed to record read operation %s %s: %v", c.Request.Method, meta.Path, err)
				}
			}
			return
		}

		writer := newBufferedResponseWriter(c.Writer)
		c.Writer = writer

		if isHeavyNonTxMutation(meta.Code) {
			panicked := false
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicked = true
						log.Printf("[panic] %s %s (requestId=%s): %v\n%s", c.Request.Method, meta.Path, requestID(c), r, debug.Stack())
					}
				}()
				c.Next()
			}()
			if panicked {
				c.Abort()
				runRollbackActions(c)
				replaceBufferedError(c, http.StatusInternalServerError, "INTERNAL_PANIC", "request processing failed")
			} else if writer.Status() >= http.StatusBadRequest {
				runRollbackActions(c)
			} else {
				runPostCommitActions(c)
				if affectsAuthorizationSnapshot(meta.Code) {
					if snapshot, err := a.buildAuthorizationSnapshot(a.db); err == nil {
						a.authorizationSnapshot.Store(snapshot)
						a.authorizationSnapshotAt.Store(time.Now().UnixNano())
					}
				}
			}
			logEntry := a.operationLogFromContext(c, meta, started)
			if err := a.db.Create(&logEntry).Error; err != nil {
				log.Printf("[audit] failed to record operation %s %s: %v", c.Request.Method, meta.Path, err)
			}
			writer.FlushToOriginal()
			return
		}

		if a.isSQLite() {
			a.writeMu.Lock()
			defer a.writeMu.Unlock()
		}
		tx := a.db.Begin()
		if tx.Error != nil {
			replaceBufferedError(c, http.StatusInternalServerError, "TRANSACTION_FAILED", "could not start transaction")
			writer.FlushToOriginal()
			return
		}
		transactionFinished := false
		c.Set(transactionContextKey, tx)
		common.SetRequestDB(c, tx)
		defer func() {
			if !transactionFinished {
				_ = tx.Rollback().Error
				runRollbackActions(c)
			}
		}()

		panicked := false
		func() {
			defer func() {
				if r := recover(); r != nil {
					panicked = true
					log.Printf("[panic] %s %s (requestId=%s): %v\n%s", c.Request.Method, meta.Path, requestID(c), r, debug.Stack())
				}
			}()
			c.Next()
		}()
		if panicked {
			c.Abort()
			_ = tx.Rollback().Error
			transactionFinished = true
			runRollbackActions(c)
			replaceBufferedError(c, http.StatusInternalServerError, "INTERNAL_PANIC", "request processing failed")
			logEntry := a.operationLogFromContext(c, meta, started)
			if err := a.db.Create(&logEntry).Error; err != nil {
				replaceBufferedError(c, http.StatusInternalServerError, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
			}
			writer.FlushToOriginal()
			return
		}

		var candidateSnapshot *authorizationSnapshot
		if writer.Status() < http.StatusBadRequest && affectsAuthorizationSnapshot(meta.Code) {
			var snapshotErr error
			candidateSnapshot, snapshotErr = a.buildAuthorizationSnapshot(tx)
			if snapshotErr != nil {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
				replaceBufferedError(c, http.StatusInternalServerError, "AUTHORIZATION_SNAPSHOT_FAILED", "authorization snapshot could not be rebuilt")
				failedLog := a.operationLogFromContext(c, meta, started)
				if err := a.db.Create(&failedLog).Error; err != nil {
					replaceBufferedError(c, http.StatusInternalServerError, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
				}
				writer.FlushToOriginal()
				return
			}
		}

		logEntry := a.operationLogFromContext(c, meta, started)
		commitFailure, _ := c.Get("commitSecurityFailure")
		if writer.Status() < http.StatusBadRequest || commitFailure == true {
			if err := tx.Create(&logEntry).Error; err != nil {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
				replaceBufferedError(c, http.StatusInternalServerError, "AUDIT_WRITE_FAILED", "operation could not be audited")
				writer.FlushToOriginal()
				return
			}
			if err := tx.Commit().Error; err != nil {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
				replaceBufferedError(c, http.StatusInternalServerError, "COMMIT_FAILED", "operation could not be committed")
				writer.FlushToOriginal()
				return
			}
			transactionFinished = true
			runPostCommitActions(c)
			if candidateSnapshot != nil {
				a.authorizationSnapshot.Store(candidateSnapshot)
				a.authorizationSnapshotAt.Store(time.Now().UnixNano())
			}
		} else {
			_ = tx.Rollback().Error
			transactionFinished = true
			runRollbackActions(c)
			if err := a.db.Create(&logEntry).Error; err != nil {
				replaceBufferedError(c, http.StatusInternalServerError, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
			}
		}
		writer.FlushToOriginal()
	}
}

func (a *App) operationLogFromContext(c *gin.Context, meta RouteMeta, started time.Time) OperationLog {
	status := c.Writer.Status()
	result := "SUCCESS"
	if status < http.StatusOK || status >= http.StatusBadRequest {
		result = "FAILURE"
	}
	errorKeyValue, _ := c.Get("errorKey")
	errorKey, _ := errorKeyValue.(string)
	entry := OperationLog{RequestID: requestID(c), Method: c.Request.Method, Path: meta.Path, StatusCode: status, Result: result, ErrorKey: errorKey, Detail: meta.Code + " · " + meta.Name, DurationMS: time.Since(started).Milliseconds(), IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent(), CreatedAt: time.Now().UTC()}
	if identity, ok := currentIdentity(c); ok {
		entry.UserID = &identity.User.ID
		entry.Username = identity.User.Username
	}
	return entry
}

func replaceBufferedError(c *gin.Context, status int, key, message string) {
	writer, ok := c.Writer.(*bufferedResponseWriter)
	if !ok {
		return
	}
	writer.Reset()
	c.Set("errorKey", key)
	c.JSON(status, envelope{Code: status, Msg: message, Error: apiError{Key: key}, RequestID: requestID(c)})
}

type bufferedResponseWriter struct {
	original gin.ResponseWriter
	header   http.Header
	body     bytes.Buffer
	status   int
	written  bool
}

func newBufferedResponseWriter(original gin.ResponseWriter) *bufferedResponseWriter {
	return &bufferedResponseWriter{original: original, header: original.Header().Clone(), status: http.StatusOK}
}
func (w *bufferedResponseWriter) Header() http.Header { return w.header }
func (w *bufferedResponseWriter) Write(data []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(data)
}
func (w *bufferedResponseWriter) WriteString(value string) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.WriteString(value)
}
func (w *bufferedResponseWriter) WriteHeader(status int) {
	if w.written {
		return
	}
	w.status = status
	w.written = true
}
func (w *bufferedResponseWriter) WriteHeaderNow() {
	if !w.written {
		w.status = http.StatusOK
		w.written = true
	}
}
func (w *bufferedResponseWriter) Status() int   { return w.status }
func (w *bufferedResponseWriter) Size() int     { return w.body.Len() }
func (w *bufferedResponseWriter) Written() bool { return w.written }
func (w *bufferedResponseWriter) Reset() {
	w.header = w.original.Header().Clone()
	w.body.Reset()
	w.status = http.StatusOK
	w.written = false
}
func (w *bufferedResponseWriter) Flush()                   {}
func (w *bufferedResponseWriter) CloseNotify() <-chan bool { return w.original.CloseNotify() }
func (w *bufferedResponseWriter) Pusher() http.Pusher      { return w.original.Pusher() }
func (w *bufferedResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, fmt.Errorf("hijacking is unavailable for buffered API responses")
}
func (w *bufferedResponseWriter) FlushToOriginal() {
	destination := w.original.Header()
	for key := range destination {
		destination.Del(key)
	}
	for key, values := range w.header {
		for _, value := range values {
			destination.Add(key, value)
		}
	}
	w.original.WriteHeader(w.status)
	_, _ = w.original.Write(w.body.Bytes())
}
