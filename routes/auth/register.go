package auth

import (
	"net/http"

	"github.com/eryajf/xirang/public/common"
	"github.com/gin-gonic/gin"
)

type Registrar interface {
	Register(common.RouteMeta, gin.HandlerFunc)
}

func Register(r Registrar, handlers map[string]gin.HandlerFunc) {
	register := func(method, path, code, name, access string) {
		r.Register(common.RouteMeta{Method: method, Path: path, Code: code, Name: name, Group: "认证", AccessType: access}, handlers[code])
	}
	register(http.MethodPost, "/api/v1/auth/login", "auth.login", "登录", common.AccessPublic)
	register(http.MethodPost, "/api/v1/auth/register", "auth.register", "注册", common.AccessPublic)
	register(http.MethodPost, "/api/v1/auth/refresh", "auth.refresh", "刷新会话", common.AccessPublic)
	register(http.MethodPost, "/api/v1/auth/logout", "auth.logout", "退出登录", common.AccessAuthenticated)
	register(http.MethodPost, "/api/v1/auth/logout-all", "auth.logout_all", "退出全部会话", common.AccessAuthenticated)
	register(http.MethodGet, "/api/v1/auth/me", "auth.me", "当前用户", common.AccessAuthenticated)
	register(http.MethodPut, "/api/v1/auth/me", "auth.profile.update", "更新个人资料", common.AccessAuthenticated)
	register(http.MethodGet, "/api/v1/auth/me/routes", "auth.routes", "当前用户路由", common.AccessAuthenticated)
	register(http.MethodPut, "/api/v1/auth/me/password", "auth.password", "修改密码", common.AccessAuthenticated)
	register(http.MethodGet, "/api/v1/auth/sessions", "auth.sessions.list", "活跃会话列表", common.AccessAuthenticated)
	register(http.MethodDelete, "/api/v1/auth/sessions/:id", "auth.sessions.revoke", "吊销指定会话", common.AccessAuthenticated)
}
