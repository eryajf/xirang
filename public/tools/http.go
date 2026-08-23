// Package tools contains transport-neutral HTTP helpers shared by controllers
// and middleware. It owns the API envelope so every controller emits the same
// public contract.
package tools

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	Data      any    `json:"data,omitempty"`
	Error     any    `json:"error,omitempty"`
	RequestID string `json:"requestId"`
}
type Page struct {
	Records any   `json:"records"`
	Current int   `json:"current"`
	Size    int   `json:"size"`
	Total   int64 `json:"total"`
}
type APIError struct {
	Key     string `json:"key"`
	Details any    `json:"details,omitempty"`
}

func RequestID(c *gin.Context) string {
	value, _ := c.Get("requestId")
	id, _ := value.(string)
	return id
}
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Code: 200, Msg: "success", Data: data, RequestID: RequestID(c)})
}
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Envelope{Code: 200, Msg: "created", Data: data, RequestID: RequestID(c)})
}
func Fail(c *gin.Context, status int, code, message string) {
	c.Set("errorKey", code)
	c.AbortWithStatusJSON(status, Envelope{Code: status, Msg: message, Error: APIError{Key: code}, RequestID: RequestID(c)})
}
func FailWithDetails(c *gin.Context, status int, code, message string, details any) {
	c.Set("errorKey", code)
	c.AbortWithStatusJSON(status, Envelope{Code: status, Msg: message, Error: APIError{Key: code, Details: details}, RequestID: RequestID(c)})
}
func BindJSON(c *gin.Context, value any) bool {
	if err := c.ShouldBindJSON(value); err != nil {
		Fail(c, http.StatusBadRequest, "INVALID_ARGUMENT", err.Error())
		return false
	}
	return true
}
func UintParam(c *gin.Context, name string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || value == 0 {
		Fail(c, http.StatusBadRequest, "INVALID_ARGUMENT", "invalid "+name)
		return 0, false
	}
	return uint(value), true
}
func Pagination(c *gin.Context) (int, int) {
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 1000 {
		size = 1000
	}
	return current, size
}
