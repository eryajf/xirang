package system

import (
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// collectMetrics intentionally keeps only process-wide counters. It avoids a
// metrics dependency and, importantly, never labels by path parameter or user
// input, so it cannot create unbounded Prometheus series.
func (a *App) collectMetrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		a.requestCount.Add(1)
		a.requestDurationNanos.Add(uint64(time.Since(started)))
	}
}

func (a *App) metrics(c *gin.Context) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = fmt.Fprintf(c.Writer, "# HELP xirang_up Whether the XiRang process is available.\n# TYPE xirang_up gauge\nxirang_up 1\n")
	_, _ = fmt.Fprintf(c.Writer, "# HELP xirang_http_requests_total Completed HTTP requests.\n# TYPE xirang_http_requests_total counter\nxirang_http_requests_total %d\n", a.requestCount.Load())
	_, _ = fmt.Fprintf(c.Writer, "# HELP xirang_http_request_duration_seconds_total Aggregate HTTP request duration.\n# TYPE xirang_http_request_duration_seconds_total counter\nxirang_http_request_duration_seconds_total %.9f\n", float64(a.requestDurationNanos.Load())/float64(time.Second))
	_, _ = fmt.Fprintf(c.Writer, "# HELP xirang_uptime_seconds Process uptime.\n# TYPE xirang_uptime_seconds gauge\nxirang_uptime_seconds %.3f\n", time.Since(a.startedAt).Seconds())
	_, _ = fmt.Fprintf(c.Writer, "# HELP xirang_go_heap_alloc_bytes Allocated Go heap bytes.\n# TYPE xirang_go_heap_alloc_bytes gauge\nxirang_go_heap_alloc_bytes %d\n", memory.HeapAlloc)
}

func (a *App) openAPI(c *gin.Context) {
	paths := make(map[string]map[string]any, len(a.routes))
	routes := append([]RouteMeta(nil), a.routes...)
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path == routes[j].Path {
			return routes[i].Method < routes[j].Method
		}
		return routes[i].Path < routes[j].Path
	})
	for _, route := range routes {
		path := openAPIPath(route.Path)
		if paths[path] == nil {
			paths[path] = map[string]any{}
		}
		operation := map[string]any{
			"operationId": route.Code,
			"summary":     route.Name,
			"description": route.Description,
			"tags":        []string{route.Group},
			"responses":   map[string]any{"200": map[string]string{"description": "Success"}, "401": map[string]string{"description": "Unauthenticated"}, "403": map[string]string{"description": "Forbidden"}},
		}
		if route.AccessType != AccessPublic {
			operation["security"] = []map[string][]string{{"bearerAuth": []string{}}}
		}
		paths[path][strings.ToLower(route.Method)] = operation
	}
	c.JSON(http.StatusOK, gin.H{
		"openapi":    "3.0.3",
		"info":       gin.H{"title": "XiRang Admin API", "version": "v1"},
		"paths":      paths,
		"components": gin.H{"securitySchemes": gin.H{"bearerAuth": gin.H{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}}},
	})
}

func openAPIPath(path string) string {
	parts := strings.Split(path, "/")
	for index, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[index] = "{" + strings.TrimPrefix(part, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}
