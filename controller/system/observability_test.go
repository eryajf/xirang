package system

import (
	"net/http"
	"strings"
	"testing"
)

func TestOpenAPIAndMetricsAreExposed(t *testing.T) {
	app := newTestApp(t)
	openAPI := performJSON(app, http.MethodGet, "/openapi.json", nil, nil)
	if openAPI.Code != http.StatusOK || !strings.Contains(openAPI.Body.String(), `"/api/v1/users"`) || !strings.Contains(openAPI.Body.String(), `"operationId":"user.list"`) {
		t.Fatalf("openapi response = %d %s", openAPI.Code, openAPI.Body.String())
	}
	metrics := performJSON(app, http.MethodGet, "/metrics", nil, nil)
	if metrics.Code != http.StatusOK || !strings.Contains(metrics.Body.String(), "xirang_up 1") || !strings.Contains(metrics.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("metrics response = %d %s", metrics.Code, metrics.Body.String())
	}
}
