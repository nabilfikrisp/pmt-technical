package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/logger"
	"pmt-technical/internal/server"
)

func TestRecoveryLogsPanicWithRequestID(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	output := logger.New(&logs, "api")
	router := gin.New()
	router.Use(server.AccessLog(output), server.Recovery(output))
	const route = "/api/panic/:id"
	router.GET(route, func(_ *gin.Context) { panic("private-panic-value") })

	const path = "/api/panic/private-id?token=private-query"
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	request.AddCookie(&http.Cookie{Name: "session", Value: "private-cookie"})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	requestID := response.Header().Get("X-Request-ID")
	if response.Code != http.StatusInternalServerError || requestID == "" {
		t.Fatalf("response status = %d, request ID = %q", response.Code, requestID)
	}
	if strings.Contains(logs.String(), "private-") {
		t.Fatal("panic logs contain private request data or the panic value")
	}

	var entries [2]struct {
		Event     string `json:"event"`
		RequestID string `json:"request_id"`
		Route     string `json:"route"`
		PanicType string `json:"panic_type"`
		Stack     string `json:"stack"`
		Status    int    `json:"status"`
	}
	decoder := json.NewDecoder(&logs)
	for i := range entries {
		if err := decoder.Decode(&entries[i]); err != nil {
			t.Fatal(err)
		}
		if entries[i].RequestID != requestID || entries[i].Route != route {
			t.Fatalf("log %d has request ID %q and route %q", i, entries[i].RequestID, entries[i].Route)
		}
	}
	panicLog, accessLog := entries[0], entries[1]
	if panicLog.Event != "http_panic" || panicLog.PanicType != "string" || panicLog.Stack == "" {
		t.Fatal("missing panic diagnostics")
	}
	if accessLog.Event != "http_request" || accessLog.Status != http.StatusInternalServerError {
		t.Fatalf("unexpected access log: %+v", accessLog)
	}
}
