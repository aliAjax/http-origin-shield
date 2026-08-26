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
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	result, err := h.Service.Purge(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
