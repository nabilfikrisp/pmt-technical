package handler_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/modules/subscribers/handler"
	"pmt-technical/internal/testutil"
)

func TestSubscriberHTTP_GetByID(t *testing.T) {
	t.Parallel()
	config := testutil.MigratePostgres(t, os.DirFS("../../../../migrations/psql"))
	pool := testutil.OpenPostgres(t, t.Context(), config)
	router := gin.New()
	useCase := subscribers.NewUseCase(subscribers.NewRepo(pool))
	handler.NewHandler(useCase).RegisterRoutes(router.Group("/api"))

	for _, tc := range []struct {
		id     string
		status int
	}{
		{"SUB01", http.StatusOK},
		{"missing", http.StatusNotFound},
		{"SUB%0001", http.StatusBadRequest},
		{"SUB%FF01", http.StatusBadRequest},
	} {
		t.Run(tc.id, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/subscribers/"+tc.id, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Errorf("GET /api/subscribers/%s returned %d, want %d", tc.id, response.Code, tc.status)
			}
		})
	}
}
