package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/server"
)

func TestFrontendRoutes(t *testing.T) {
	t.Parallel()

	router := gin.New()
	router.Group("/api").GET("/usages", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []string{}})
	})
	server.RegisterFrontend(router, fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><main>Usage Tracker</main>")},
		"assets/app.js": {Data: []byte("console.log('app')")},
	})

	for _, tc := range []struct {
		method      string
		path        string
		status      int
		contentType string
		body        string
	}{
		{http.MethodGet, "/", http.StatusOK, "text/html", "Usage Tracker"},
		{http.MethodGet, "/usages", http.StatusOK, "text/html", "Usage Tracker"},
		{http.MethodGet, "/subscribers", http.StatusOK, "text/html", "Usage Tracker"},
		{http.MethodGet, "/assets/app.js", http.StatusOK, "", "console.log"},
		{http.MethodGet, "/assets/missing", http.StatusNotFound, "", ""},
		{http.MethodGet, "/api/usages", http.StatusOK, "application/json", `"items":[]`},
		{http.MethodGet, "/api/missing", http.StatusNotFound, "application/json", "API route not found"},
		{http.MethodPost, "/usages", http.StatusNotFound, "", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d", response.Code, tc.status)
			}
			if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, tc.contentType) {
				t.Errorf("content type = %q, want %q", contentType, tc.contentType)
			}
			body := response.Body.String()
			if !strings.Contains(body, tc.body) || (tc.body == "" && strings.Contains(body, "Usage Tracker")) {
				t.Errorf("unexpected response body %q", body)
			}
		})
	}
}
