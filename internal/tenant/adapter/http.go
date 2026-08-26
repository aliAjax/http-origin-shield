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
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	if err := h.Manager.Put(r.Context(), t); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
