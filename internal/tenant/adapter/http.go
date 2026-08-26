package adapter

import (
	"encoding/json"
	app "github.com/enterprise-labs/http-origin-shield/internal/tenant/application"
	tenant "github.com/enterprise-labs/http-origin-shield/internal/tenant/domain"
	"net/http"
)

type Handler struct{ Manager *app.Manager }

func (h Handler) Put(w http.ResponseWriter, r *http.Request) {
	var t tenant.Tenant
	_ = json.NewDecoder(r.Body).Decode(&t)
	_ = h.Manager.Put(r.Context(), t)
	w.WriteHeader(http.StatusNoContent)
}
