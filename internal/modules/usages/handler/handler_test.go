package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/usages"
	"pmt-technical/internal/modules/usages/handler"
	"pmt-technical/internal/testutil"
)

func TestUsageHTTP_CreateThenList(t *testing.T) {
	t.Parallel()
	router := newUsageRouter(t)
	response := requestUsage(t, router, http.MethodPost, "/api/usages",
		`{"subscriberId":"SUB03","callMinutes":0,"smsCount":8,"dataUsageMB":1200}`, http.StatusCreated)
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
	if created["subscriberId"] != "SUB03" || created["callMinutes"] != float64(0) ||
		created["smsCount"] != float64(8) || created["dataUsageMB"] != float64(1200) {
		t.Fatalf("unexpected created record: %v", created)
	}

	all := listUsage(t, router, "/api/usages")
	if all.Page != 1 || all.Limit != 10 || all.Total != 9 || len(all.Items) != 9 ||
		all.Items[0]["subscriberId"] != "SUB01" || !reflect.DeepEqual(all.Items[8], created) {
		t.Fatalf("expected the seed records followed by the created record, got %v", all)
	}
	filtered := listUsage(t, router, "/api/usages?subscriberId=SUB03")
	if filtered.Total != 2 || len(filtered.Items) != 2 || !reflect.DeepEqual(filtered.Items[1], created) {
		t.Fatalf("expected the seed record and the created record, got %v", filtered)
	}
}

func TestUsageHTTP_Create_RejectsInvalidRequests(t *testing.T) {
	t.Parallel()
	router := newUsageRouter(t)
	before := listUsage(t, router, "/api/usages")
	for _, tc := range []struct {
		name string
		body string
	}{
		{"missing counter", `{"subscriberId":"SUB01","callMinutes":0,"smsCount":0}`},
		{"negative counter", `{"subscriberId":"SUB01","callMinutes":-1,"smsCount":0,"dataUsageMB":0}`},
		{"all counters zero", `{"subscriberId":"SUB01","callMinutes":0,"smsCount":0,"dataUsageMB":0}`},
		{"blank subscriber ID", `{"subscriberId":" ","callMinutes":0,"smsCount":0,"dataUsageMB":0}`},
		{"NUL in subscriber ID", `{"subscriberId":"SUB\u000001","callMinutes":0,"smsCount":0,"dataUsageMB":0}`},
		{
			"oversized subscriber ID",
			`{"subscriberId":"` + strings.Repeat("A", 33) + `","callMinutes":0,"smsCount":0,"dataUsageMB":0}`,
		},
		{"multiple JSON values", `{"subscriberId":"SUB01","callMinutes":0,"smsCount":0,"dataUsageMB":0}{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestUsage(t, router, http.MethodPost, "/api/usages", tc.body, http.StatusBadRequest)
		})
	}
	t.Run("unknown subscriber", func(t *testing.T) {
		response := requestUsage(t, router, http.MethodPost, "/api/usages",
			`{"subscriberId":"SUB07","callMinutes":1,"smsCount":0,"dataUsageMB":0}`, http.StatusNotFound)
		if got := strings.TrimSpace(response.Body.String()); got != `{"error":"subscriber not found"}` {
			t.Fatalf("unexpected error response %s", got)
		}
	})
	if after := listUsage(t, router, "/api/usages"); !reflect.DeepEqual(after, before) {
		t.Fatalf("usage changed after rejected requests: before = %v, after = %v", before, after)
	}
}

func TestUsageHTTP_List_Pagination(t *testing.T) {
	t.Parallel()
	router := newUsageRouter(t)
	for _, tc := range []struct {
		name    string
		path    string
		page    int
		limit   int
		total   int
		minutes []int
	}{
		{"all records", "/api/usages?page=2&limit=2", 2, 2, 8, []int{90, 85}},
		{"filter before paging", "/api/usages?subscriberId=SUB02&page=2&limit=1", 2, 1, 2, []int{85}},
		{"page past end", "/api/usages?subscriberId=SUB01&page=3&limit=1", 3, 1, 2, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := listUsage(t, router, tc.path)
			if got.Page != tc.page || got.Limit != tc.limit || got.Total != tc.total ||
				got.Items == nil || len(got.Items) != len(tc.minutes) {
				t.Fatalf("unexpected page: %+v", got)
			}
			for i, minutes := range tc.minutes {
				if got.Items[i]["callMinutes"] != float64(minutes) {
					t.Fatalf("item %d: want %d call minutes, got %v", i, minutes, got.Items[i])
				}
			}
		})
	}
	requestUsage(t, router, http.MethodGet, "/api/usages?limit=101", "", http.StatusBadRequest)
	requestUsage(t, router, http.MethodGet, "/api/usages?page=bad", "", http.StatusBadRequest)
}

func TestUsageHTTP_List_RejectsMalformedSubscriberID(t *testing.T) {
	t.Parallel()
	router := newUsageRouter(t)
	requestUsage(t, router, http.MethodGet, "/api/usages?subscriberId=SUB%0001", "", http.StatusBadRequest)
	requestUsage(t, router, http.MethodGet, "/api/usages?subscriberId=SUB%FF01", "", http.StatusBadRequest)
}

func newUsageRouter(t *testing.T) http.Handler {
	t.Helper()
	config := testutil.MigratePostgres(t, os.DirFS("../../../../migrations/psql"))
	pool := testutil.OpenPostgres(t, t.Context(), config)
	router := gin.New()
	useCase := usages.NewUseCase(usages.NewRepo(pool))
	handler.NewHandler(useCase).RegisterRoutes(router.Group("/api"))
	return router
}

type usagePage struct {
	Items []map[string]any `json:"items"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
	Total int              `json:"total"`
}

func listUsage(t *testing.T, router http.Handler, path string) usagePage {
	t.Helper()
	response := requestUsage(t, router, http.MethodGet, path, "", http.StatusOK)
	var result usagePage
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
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
