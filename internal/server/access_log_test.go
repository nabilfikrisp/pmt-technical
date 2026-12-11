package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/logger"
	"pmt-technical/internal/modules/usages"
	usageHandler "pmt-technical/internal/modules/usages/handler"
	"pmt-technical/internal/server"
)

func TestAccessLog(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	accessLog := logger.New(&logs, "api")

	router := gin.New()
	router.Use(server.AccessLog(accessLog), server.Recovery(accessLog))
	router.GET("/api/subscribers/:id", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/usages", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET(server.HealthPath, func(c *gin.Context) { c.Status(http.StatusOK) })
	usageHandler.NewHandler(usages.NewUseCase(failingUsageRepo{})).RegisterRoutes(router.Group("/api"))

	cases := []struct {
		path, route, logError string
		status                int
	}{
		{"/api/subscribers/private-id?key=private-query", "/api/subscribers/:id", "", http.StatusOK},
		{"/api/missing", "unmatched", "", http.StatusNotFound},
		{"/api/usages", "/api/usages", usageFailure, http.StatusInternalServerError},
		{"/usages", "", "", http.StatusOK},
		{server.HealthPath, "", "", http.StatusOK},
	}

	var requestIDs []string
	for _, tc := range cases {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != tc.status {
			t.Fatalf("%s: status = %d, want %d", tc.path, response.Code, tc.status)
		}
		if tc.logError != "" && response.Body.String() != `{"error":"could not retrieve usages"}` {
			t.Fatalf("%s: unexpected error response: %s", tc.path, response.Body)
		}
		id := response.Header().Get("X-Request-ID")
		if (id == "") != (tc.route == "") {
			t.Fatalf("%s: unexpected request ID %q", tc.path, id)
		}
		if id != "" {
			requestIDs = append(requestIDs, id)
		}
	}

	if strings.Contains(logs.String(), "private-") {
		t.Fatal("access logs contain private request data")
	}

	lines := strings.Split(strings.TrimSuffix(logs.String(), "\n"), "\n")
	if len(lines) != len(requestIDs) {
		t.Fatalf("got %d lines, want %d", len(lines), len(requestIDs))
	}
	seen := make(map[string]bool)
	for i, id := range requestIDs {
		var entry struct {
			Time       string `json:"time"`
			Level      string `json:"level"`
			Service    string `json:"service"`
			PID        int    `json:"pid"`
			Event      string `json:"event"`
			RequestID  string `json:"request_id"`
			Method     string `json:"method"`
			Route      string `json:"route"`
			Status     int    `json:"status"`
			DurationMS *int64 `json:"duration_ms"`
			Error      string `json:"error"`
		}
		if err := json.Unmarshal([]byte(lines[i]), &entry); err != nil {
			t.Fatal(err)
		}
		if seen[id] || entry.RequestID != id || entry.Route != cases[i].route || entry.Status != cases[i].status {
			t.Fatalf("unexpected request log: %+v", entry)
		}
		level := "info"
		if cases[i].status >= http.StatusInternalServerError {
			level = "error"
		}
		if entry.Level != level || entry.Error != cases[i].logError || !strings.HasSuffix(entry.Time, "Z") ||
			entry.Service != "api" ||
			entry.PID != os.Getpid() || entry.Event != "http_request" || entry.Method != http.MethodGet ||
			entry.DurationMS == nil || *entry.DurationMS < 0 {
			t.Fatalf("unexpected log fields: %+v", entry)
		}
		seen[id] = true
	}
}

const usageFailure = "usages - PostgresRepository.List - list usages: storage unavailable"

type failingUsageRepo struct {
	usages.Repository
}

func (failingUsageRepo) List(context.Context, string, int, int) ([]usages.Usage, int, error) {
	return nil, 0, errors.New(usageFailure)
}
