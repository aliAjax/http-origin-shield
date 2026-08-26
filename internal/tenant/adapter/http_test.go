package adapter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	app "github.com/enterprise-labs/http-origin-shield/internal/tenant/application"
)

func TestTenantPutRejectsEmptyBody(t *testing.T) {
	h := Handler{Manager: app.NewManager("X-Tenant-ID", 1024)}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/control/v1/tenants/empty", nil)
	h.Put(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("empty body should be rejected, got %d", w.Code)
	}
}
