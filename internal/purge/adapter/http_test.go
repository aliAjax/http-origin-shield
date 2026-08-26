package adapter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	app "github.com/enterprise-labs/http-origin-shield/internal/purge/application"
)

func TestPurgeHandlerRejectsEmptyRequest(t *testing.T) {
	h := Handler{Service: app.Service{}}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/control/v1/purge", nil)
	h.Purge(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("empty purge request should be rejected, got %d", w.Code)
	}
}
