package system

import (
	"github.com/eryajf/xirang/public/tools"
	"github.com/gin-gonic/gin"
)

type envelope = tools.Envelope
type page = tools.Page
type apiError = tools.APIError

func requestID(c *gin.Context) string                       { return tools.RequestID(c) }
func ok(c *gin.Context, data any)                           { tools.OK(c, data) }
func created(c *gin.Context, data any)                      { tools.Created(c, data) }
func fail(c *gin.Context, status int, code, message string) { tools.Fail(c, status, code, message) }
func failWithDetails(c *gin.Context, status int, code, message string, details any) {
	tools.FailWithDetails(c, status, code, message, details)
}
func bind(c *gin.Context, value any) bool                { return tools.BindJSON(c, value) }
func uintParam(c *gin.Context, name string) (uint, bool) { return tools.UintParam(c, name) }
func pagination(c *gin.Context) (int, int)               { return tools.Pagination(c) }
