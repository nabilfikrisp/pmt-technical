package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/usages"
	"pmt-technical/internal/modules/usages/handler"
	"pmt-technical/internal/modules/usages/repo/memory"
)

func TestUsageHTTP_CreateThenList(t *testing.T) {
	router := newUsageRouter([]usages.Usage{{SubscriberID: "SUB01"}})
	response := requestUsage(t, router, http.MethodPost, "/usages",
		`{"subscriberId":"SUB02","callMinutes":0,"smsCount":8,"dataUsageMB":1200}`, http.StatusCreated)
	var created map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	timestamp, ok := created["timestamp"].(string)
	if !ok {
		t.Fatalf("expected a timestamp, got %v", created["timestamp"])
	}
	if _, err := time.Parse(time.RFC3339Nano, timestamp); err != nil || !strings.HasSuffix(timestamp, "Z") {
		t.Fatalf("expected an RFC 3339 timestamp in UTC, got %q", timestamp)
	}
	if created["subscriberId"] != "SUB02" || created["callMinutes"] != float64(0) ||
		created["smsCount"] != float64(8) || created["dataUsageMB"] != float64(1200) {
		t.Fatalf("unexpected created record: %v", created)
	}

	all := listUsage(t, router, "/usages")
	if len(all) != 2 || all[0]["subscriberId"] != "SUB01" || !reflect.DeepEqual(all[1], created) {
		t.Fatalf("expected the seed record followed by the created record, got %v", all)
	}
	filtered := listUsage(t, router, "/usages?subscriberId=SUB02")
	if len(filtered) != 1 || !reflect.DeepEqual(filtered[0], created) {
		t.Fatalf("expected only the created record, got %v", filtered)
	}
}

func TestUsageHTTP_Create_RejectsInvalidRequests(t *testing.T) {
	router := newUsageRouter(nil)
	for _, tc := range []struct {
		name string
		body string
	}{
		{"missing counter", `{"subscriberId":"SUB01","callMinutes":0,"smsCount":0}`},
		{"negative counter", `{"subscriberId":"SUB01","callMinutes":-1,"smsCount":0,"dataUsageMB":0}`},
		{"blank subscriber ID", `{"subscriberId":" ","callMinutes":0,"smsCount":0,"dataUsageMB":0}`},
		{"multiple JSON values", `{"subscriberId":"SUB01","callMinutes":0,"smsCount":0,"dataUsageMB":0}{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestUsage(t, router, http.MethodPost, "/usages", tc.body, http.StatusBadRequest)
		})
	}
	if items := listUsage(t, router, "/usages"); items == nil || len(items) != 0 {
		t.Fatalf("expected a JSON empty array after rejected requests, got %#v", items)
	}
}

func newUsageRouter(initial []usages.Usage) http.Handler {
	router := gin.New()
	useCase := usages.NewUseCase(memory.NewRepo(initial))
	handler.NewHandler(useCase).RegisterRoutes(router)
	return router
}

func listUsage(t *testing.T, router http.Handler, path string) []map[string]any {
	t.Helper()
	response := requestUsage(t, router, http.MethodGet, path, "", http.StatusOK)
	var result struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result.Items
}

func requestUsage(t *testing.T, router http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != status {
		t.Fatalf("%s %s returned %d, want %d; body = %s", method, path, response.Code, status, response.Body)
	}
	return response
}
