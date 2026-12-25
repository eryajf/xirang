package system

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/eryajf/xirang/middleware"
	"github.com/eryajf/xirang/modules"
	"github.com/eryajf/xirang/public/common"
	authroutes "github.com/eryajf/xirang/routes/auth"
	systemroutes "github.com/eryajf/xirang/routes/system"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	AccessPublic        = common.AccessPublic
	AccessAuthenticated = common.AccessAuthenticated
	AccessPermissioned  = common.AccessPermissioned
	AccessInternal      = common.AccessInternal
)

type RouteMeta = common.RouteMeta

type App struct {
	cfg                     Config
	db                      *gorm.DB
	engine                        *gin.Engine
	routes                        []RouteMeta
	routeIndex                    map[string]struct{}
	webFS                         fs.FS
	components                    map[string]string
	componentManifestHash         string
	registrationRateMu            sync.Mutex
	registrationAttempts          map[string][]time.Time
	registrationAttemptsCleanedAt time.Time
	loginRateMu                   sync.Mutex
	loginAttempts                 map[string][]time.Time
	loginIPAttempts               map[string][]time.Time
	loginAttemptsCleanedAt        time.Time
	writeMu                       sync.Mutex
	authorizationRefreshMu        sync.Mutex
	authorizationSnapshot         atomic.Value
	authorizationSnapshotAt       atomic.Int64
	startedAt                     time.Time
	requestCount                  atomic.Uint64
	request2xxCount               atomic.Uint64
	request4xxCount               atomic.Uint64
	request5xxCount               atomic.Uint64
	requestDurationNanos          atomic.Uint64
}

func New(webFS fs.FS) (*App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	db, err := openDatabase(cfg)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		return nil, err
	}
	if err := modules.MigrateAll(db); err != nil {
		return nil, err
	}
	if err := seed(db, cfg); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o750); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.BusinessFileDir, 0o750); err != nil {
		return nil, err
	}
	if err := cleanupStaleBrandAssets(db, cfg.UploadDir, time.Now().UTC().Add(-24*time.Hour)); err != nil {
		return nil, fmt.Errorf("cleanup stale brand assets: %w", err)
	}
	gin.SetMode(cfg.Mode)
	components, manifestHash, err := loadComponentManifest(webFS)
	if err != nil {
		return nil, err
	}
	engine := gin.New()
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("configure trusted proxies: %w", err)
	}
	a := &App{cfg: cfg, db: db, engine: engine, routeIndex: map[string]struct{}{}, webFS: webFS, components: components, componentManifestHash: manifestHash, registrationAttempts: map[string][]time.Time{}, loginAttempts: map[string][]time.Time{}, loginIPAttempts: map[string][]time.Time{}, startedAt: time.Now().UTC()}
	if err := a.validateStoredMenuComponents(); err != nil {
		return nil, err
	}
	a.setup()
	if err := syncReferenceMenus(a.db, cfg.ReferenceMenus); err != nil {
		return nil, fmt.Errorf("sync reference menu visibility: %w", err)
	}
	if err := a.seedCoreAPIResources(); err != nil {
		return nil, err
	}
	if cfg.DemoData {
		if err := seedDemoAPIPermissions(a.db); err != nil {
			return nil, fmt.Errorf("seed demo API permissions: %w", err)
		}
	}
	snapshot, err := a.buildAuthorizationSnapshot(a.db)
	if err != nil {
		return nil, fmt.Errorf("build authorization snapshot: %w", err)
	}
	a.authorizationSnapshot.Store(snapshot)
	a.authorizationSnapshotAt.Store(time.Now().UnixNano())
	return a, nil
}

func (a *App) validateStoredMenuComponents() error {
	var menus []Menu
	if err := a.db.Where("type = ?", "PAGE").Find(&menus).Error; err != nil {
		return err
	}
	for _, menu := range menus {
		if _, exists := a.components[menu.Component]; !exists {
			return fmt.Errorf("menu %q references unknown component %q", menu.Name, menu.Component)
		}
	}
	return nil
}

func (a *App) Handler() http.Handler { return a.engine }
func (a *App) Address() string       { return fmt.Sprintf("0.0.0.0:%d", a.cfg.Port) }

// Database is exposed only to the composition root when it constructs the
// transaction-bound ServiceGroup. Request handlers use a scoped DB instead.
func (a *App) Database() *gorm.DB { return a.db }

// DB implements module.Registrar so compiled business modules can resolve the
// request-scoped transaction via common.RequestDB(c, registrar.DB()).
func (a *App) DB() *gorm.DB { return a.db }

func (a *App) Close() error {
	sqlDB, err := a.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (a *App) setup() {
	a.engine.HandleMethodNotAllowed = true
	a.engine.Use(gin.Recovery(), middleware.RequestID(), middleware.SecurityHeaders(), middleware.CORS(a.cfg.AllowedOrigins), a.collectMetrics(), a.unclassifiedAPIGate())
	a.engine.GET("/healthz", a.health)
	a.engine.GET("/readyz", a.ready)
	if a.cfg.ExposeOpenAPI {
		a.engine.GET("/openapi.json", a.openAPI)
	}
	if a.cfg.ExposeMetrics {
		a.engine.GET("/metrics", a.metrics)
	}
	a.registerRoutes()
	a.engine.StaticFS("/uploads/branding", http.Dir(a.cfg.UploadDir))
	a.setupStaticFallback()
}

func (a *App) register(meta RouteMeta, handlers ...gin.HandlerFunc) {
	meta.Method = strings.ToUpper(meta.Method)
	meta.Path = normalizePath(meta.Path)
	if meta.Handler == "" && len(handlers) > 0 {
		meta.Handler = runtime.FuncForPC(reflect.ValueOf(handlers[len(handlers)-1]).Pointer()).Name()
	}
	a.routes = append(a.routes, meta)
	if a.routeIndex == nil {
		a.routeIndex = map[string]struct{}{}
	}
	a.routeIndex[meta.Method+" "+meta.Path] = struct{}{}
	chain := make([]gin.HandlerFunc, 0, len(handlers)+2)
	chain = append(chain, a.transactionAndAudit(meta))
	if meta.AccessType != AccessPublic {
		chain = append(chain, a.authenticate())
		if isMutation(meta.Method) {
			chain = append(chain, a.csrf())
		}
	}
	if meta.AccessType == AccessPermissioned || meta.AccessType == AccessInternal {
		chain = append(chain, a.authorize(meta))
	}
	chain = append(chain, handlers...)
	a.engine.Handle(meta.Method, meta.Path, chain...)
}

// Register implements the route-group registrar. Route declarations reside in
// routes/auth and routes/system; this method only applies the common middleware
// and discovery contract.
func (a *App) Register(meta common.RouteMeta, handler gin.HandlerFunc) {
	a.register(meta, handler)
}

func (a *App) registerRoutes() {
	authroutes.Register(a, map[string]gin.HandlerFunc{
		"auth.login": a.login, "auth.register": a.registerUser, "auth.refresh": a.refresh,
		"auth.logout": a.logout, "auth.logout_all": a.logoutAll, "auth.me": a.me,
		"auth.profile.update": a.updateProfile, "auth.routes": a.myRoutes, "auth.password": a.changePassword,
		"auth.sessions.list": a.listSessions, "auth.sessions.revoke": a.revokeSession,
	})
	systemroutes.Register(a, map[string]gin.HandlerFunc{
		"public.settings.read": a.publicSettings,
		"user.list":            a.listUsers, "user.create": a.createUser, "user.read": a.getUser, "user.update": a.updateUser, "user.delete": a.deleteUser, "user.status": a.setUserStatus, "user.roles": a.setUserRoles, "user.reset_password": a.resetUserPassword,
		"role.list": a.listRoles, "role.create": a.createRole, "role.read": a.getRole, "role.update": a.updateRole, "role.delete": a.deleteRole, "role.permissions.read": a.getRolePermissions, "role.permissions.menu": a.setRoleMenuPermissions, "role.permissions.api": a.setRoleAPIPermissions,
		"department.list": a.listDepartments, "department.create": a.createDepartment, "department.read": a.getDepartment, "department.update": a.updateDepartment, "department.delete": a.deleteDepartment,
		"menu.list": a.listMenus, "menu.create": a.createMenu, "menu.read": a.getMenu, "menu.update": a.updateMenu, "menu.delete": a.deleteMenu, "menu.components": a.menuComponents,
		"api.list": a.listAPIResources, "api.read": a.getAPIResource, "api.update": a.updateAPIResource, "api.runtime": a.runtimeAPIs, "api.reconcile.preview": a.reconcilePreview, "api.reconcile": a.reconcileAPIs,
		"audit.list": a.listLogs, "audit.read": a.getLog, "audit.purge": a.purgeLogs,
		"settings.read": a.getSettings, "settings.update": a.updateSettings, "settings.asset.upload": a.uploadAsset,
		"file.list": a.listFiles, "file.upload": a.uploadFile, "file.download": a.downloadFile, "file.delete": a.deleteFile,
		"dictionary.type.list": a.listDictionaryTypes, "dictionary.type.create": a.createDictionaryType, "dictionary.type.update": a.updateDictionaryType, "dictionary.type.delete": a.deleteDictionaryType,
		"dictionary.item.list": a.listDictionaryItems, "dictionary.item.create": a.createDictionaryItem, "dictionary.item.update": a.updateDictionaryItem, "dictionary.item.delete": a.deleteDictionaryItem,
		"dictionary.read": a.getDictionaryByCode,
	})
	modules.RegisterAll(a)
}

func normalizePath(value string) string {
	value = "/" + strings.Trim(strings.TrimSpace(value), "/")
	if value == "/" {
		return value
	}
	return strings.TrimSuffix(value, "/")
}

func (a *App) setupStaticFallback() {
	web, err := fs.Sub(a.webFS, "ui/dist")
	if err != nil {
		return
	}
	files := http.FileServer(http.FS(web))
	a.engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/api" || strings.HasPrefix(path, "/api/") {
			fail(c, http.StatusNotFound, "API_NOT_FOUND", "API endpoint not found")
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			fail(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
			return
		}
		name := strings.TrimPrefix(filepath.Clean(path), "/")
		if name != "." {
			if file, openErr := web.Open(name); openErr == nil {
				_ = file.Close()
				files.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		if filepath.Ext(path) != "" {
			c.Status(http.StatusNotFound)
			return
		}
		if !strings.Contains(strings.ToLower(c.GetHeader("Accept")), "text/html") {
			c.Status(http.StatusNotFound)
			return
		}
		data, readErr := fs.ReadFile(web, "index.html")
		if readErr != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
	a.engine.NoMethod(func(c *gin.Context) {
		if c.Request.URL.Path == "/api" || strings.HasPrefix(c.Request.URL.Path, "/api/") {
			fail(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		c.Status(http.StatusMethodNotAllowed)
	})
}

func (a *App) seedCoreAPIResources() error {
	var count int64
	if err := a.db.Model(&APIResource{}).Count(&count).Error; err != nil {
		return err
	}
	return a.db.Transaction(func(tx *gorm.DB) error {
		for _, route := range a.routes {
			resource := routeResource(route)
			var existing APIResource
			if err := tx.Where("method = ? AND path = ?", resource.Method, resource.Path).First(&existing).Error; err == nil {
				continue
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			// A stable code identifies the same operation after a route move.
			// Keep its identity, metadata and grants, and require review again
			// only for permissioned routes.
			if err := tx.Where("code = ?", resource.Code).First(&existing).Error; err == nil {
				nextLifecycle := "ACTIVE"
				if resource.AccessType == AccessPermissioned {
					nextLifecycle = "PENDING_REVIEW"
				}
				if err := tx.Model(&existing).Updates(map[string]any{
					"method": resource.Method, "path": resource.Path,
					"access_type": resource.AccessType, "handler": resource.Handler,
					"fingerprint": resource.Fingerprint, "lifecycle": nextLifecycle,
				}).Error; err != nil {
					return err
				}
				continue
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			// A brand-new database is immediately usable; later permissioned
			// routes require explicit review, while non-permissioned routes
			// (PUBLIC/AUTHENTICATED/INTERNAL) are active immediately.
			resource.Lifecycle = "PENDING_REVIEW"
			if count == 0 || resource.AccessType != AccessPermissioned {
				resource.Lifecycle = "ACTIVE"
			}
			if err := tx.Create(&resource).Error; err != nil {
				return err
			}
		}
		// Repair any non-permissioned routes previously stuck in PENDING_REVIEW
		// on upgraded databases (their lifecycle is non-editable in the UI).
		if err := tx.Model(&APIResource{}).
			Where("access_type <> ? AND lifecycle = ?", AccessPermissioned, "PENDING_REVIEW").
			Update("lifecycle", "ACTIVE").Error; err != nil {
			return err
		}
		return nil
	})
}

func routeResource(route RouteMeta) APIResource {
	return APIResource{Method: route.Method, Path: route.Path, Code: route.Code, Name: route.Name, Group: route.Group, Description: route.Description, AccessType: route.AccessType, Lifecycle: "PENDING_REVIEW", Handler: route.Handler, Fingerprint: routeFingerprint(route)}
}

func (a *App) routeSnapshot() ([]APIResource, string) {
	items := make([]APIResource, 0, len(a.routes))
	known := map[string]bool{}
	for _, route := range a.routes {
		items = append(items, routeResource(route))
		known[route.Method+" "+route.Path] = true
	}
	for _, route := range a.engine.Routes() {
		path := normalizePath(route.Path)
		key := strings.ToUpper(route.Method) + " " + path
		if !strings.HasPrefix(path, "/api/v1/") || known[key] {
			continue
		}
		meta := RouteMeta{Method: strings.ToUpper(route.Method), Path: path, Code: "unclassified." + routeFingerprint(RouteMeta{Method: route.Method, Path: path, Handler: route.Handler})[:16], Name: "未分类接口", Group: "未分类", Description: "This route was registered without XiRang metadata", AccessType: "UNCLASSIFIED", Handler: route.Handler}
		items = append(items, routeResource(meta))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Path+items[i].Method < items[j].Path+items[j].Method })
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, item.Fingerprint)
	}
	return items, tokenHash(strings.Join(parts, "|"))
}

func (a *App) unclassifiedAPIGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api/v1/") {
			c.Next()
			return
		}
		path := c.FullPath()
		if path == "" {
			c.Next()
			return
		}
		method := strings.ToUpper(c.Request.Method)
		if _, ok := a.routeIndex[method+" "+path]; ok {
			c.Next()
			return
		}
		fail(c, http.StatusForbidden, "UNCLASSIFIED_API", "API route is not registered in the permission metadata")
	}
}

func routeFingerprint(route RouteMeta) string {
	return tokenHash(strings.Join([]string{route.Method, route.Path, route.Code, route.Name, route.Group, route.Description, route.AccessType, route.Handler}, "\x00"))
}

func isNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
