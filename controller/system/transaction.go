package system

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	transactionContextKey = "adminTransaction"
	rollbackContextKey    = "adminRollbackActions"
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
// branding file, aligned with the surrounding request transaction.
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

func isMutation(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

// transactionAndAudit is the commit boundary for every API request. Mutations,
// authorization changes and their successful audit record commit atomically.
func (a *App) transactionAndAudit(meta RouteMeta) gin.HandlerFunc {
	return func(c *gin.Context) {
		writer := newBufferedResponseWriter(c.Writer)
		c.Writer = writer
		started := time.Now()
		mutation := isMutation(c.Request.Method)
		var tx *gorm.DB
		transactionFinished := false
		readLocked := false
		if mutation {
			a.authorizationMu.Lock()
			defer a.authorizationMu.Unlock()
			tx = a.db.Begin()
			if tx.Error != nil {
				replaceBufferedError(c, http.StatusInternalServerError, "TRANSACTION_FAILED", "could not start transaction")
				writer.FlushToOriginal()
				return
			}
			c.Set(transactionContextKey, tx)
			defer func() {
				if !transactionFinished {
					_ = tx.Rollback().Error
					runRollbackActions(c)
				}
			}()
		} else {
			a.authorizationMu.RLock()
			readLocked = true
			defer func() {
				if readLocked {
					a.authorizationMu.RUnlock()
				}
			}()
		}
		panicked := false
		func() {
			defer func() {
				if recover() != nil {
					panicked = true
				}
			}()
			c.Next()
		}()
		if readLocked {
			a.authorizationMu.RUnlock()
			readLocked = false
		}
		if panicked {
			c.Abort()
			if mutation {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
			}
			replaceBufferedError(c, 500, "INTERNAL_PANIC", "request processing failed")
			logEntry := a.operationLogFromContext(c, meta, started)
			if err := a.db.Create(&logEntry).Error; err != nil {
				replaceBufferedError(c, 500, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
			}
			writer.FlushToOriginal()
			return
		}

		var candidateSnapshot *authorizationSnapshot
		if mutation && writer.Status() < http.StatusBadRequest && affectsAuthorizationSnapshot(meta.Code) {
			var snapshotErr error
			candidateSnapshot, snapshotErr = a.buildAuthorizationSnapshot(tx)
			if snapshotErr != nil {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
				replaceBufferedError(c, 500, "AUTHORIZATION_SNAPSHOT_FAILED", "authorization snapshot could not be rebuilt")
				failedLog := a.operationLogFromContext(c, meta, started)
				if err := a.db.Create(&failedLog).Error; err != nil {
					replaceBufferedError(c, 500, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
				}
				writer.FlushToOriginal()
				return
			}
		}

		logEntry := a.operationLogFromContext(c, meta, started)
		if mutation {
			commitFailure, _ := c.Get("commitSecurityFailure")
			if writer.Status() < http.StatusBadRequest || commitFailure == true {
				if err := tx.Create(&logEntry).Error; err != nil {
					_ = tx.Rollback().Error
					transactionFinished = true
					runRollbackActions(c)
					replaceBufferedError(c, 500, "AUDIT_WRITE_FAILED", "operation could not be audited")
					writer.FlushToOriginal()
					return
				}
				if err := tx.Commit().Error; err != nil {
					_ = tx.Rollback().Error
					transactionFinished = true
					runRollbackActions(c)
					replaceBufferedError(c, 500, "COMMIT_FAILED", "operation could not be committed")
					writer.FlushToOriginal()
					return
				}
				transactionFinished = true
				if candidateSnapshot != nil {
					a.authorizationSnapshot.Store(candidateSnapshot)
					a.authorizationSnapshotAt.Store(time.Now().UnixNano())
				}
			} else {
				_ = tx.Rollback().Error
				transactionFinished = true
				runRollbackActions(c)
				if err := a.db.Create(&logEntry).Error; err != nil {
					replaceBufferedError(c, 500, "AUDIT_WRITE_FAILED", "failed operation could not be audited")
				}
			}
		} else if err := a.db.Create(&logEntry).Error; err != nil {
			replaceBufferedError(c, 500, "AUDIT_WRITE_FAILED", "operation could not be audited")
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
}

func newBufferedResponseWriter(original gin.ResponseWriter) *bufferedResponseWriter {
	return &bufferedResponseWriter{original: original, header: original.Header().Clone(), status: http.StatusOK}
}
func (w *bufferedResponseWriter) Header() http.Header { return w.header }
func (w *bufferedResponseWriter) Write(data []byte) (int, error) {
	if !w.Written() {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(data)
}
func (w *bufferedResponseWriter) WriteString(value string) (int, error) {
	if !w.Written() {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.WriteString(value)
}
func (w *bufferedResponseWriter) WriteHeader(status int) {
	if w.Written() {
		return
	}
	w.status = status
}
func (w *bufferedResponseWriter) WriteHeaderNow() {
	if !w.Written() {
		w.status = http.StatusOK
	}
}
func (w *bufferedResponseWriter) Status() int   { return w.status }
func (w *bufferedResponseWriter) Size() int     { return w.body.Len() }
func (w *bufferedResponseWriter) Written() bool { return w.body.Len() > 0 || w.status != http.StatusOK }
func (w *bufferedResponseWriter) Reset() {
	w.header = w.original.Header().Clone()
	w.body.Reset()
	w.status = http.StatusOK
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
