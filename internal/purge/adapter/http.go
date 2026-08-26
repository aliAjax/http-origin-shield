package adapter

import (
	"encoding/json"
	app "github.com/enterprise-labs/http-origin-shield/internal/purge/application"
	purge "github.com/enterprise-labs/http-origin-shield/internal/purge/domain"
	"net/http"
)

type Handler struct{ Service app.Service }

func (h Handler) Purge(w http.ResponseWriter, r *http.Request) {
	var req purge.Request
	_ = json.NewDecoder(r.Body).Decode(&req)
	result, _ := h.Service.Purge(r.Context(), req)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
