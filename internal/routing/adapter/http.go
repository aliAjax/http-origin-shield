package adapter

import (
	"encoding/json"
	"net/http"
	"strconv"

	app "github.com/enterprise-labs/http-origin-shield/internal/routing/application"
	routing "github.com/enterprise-labs/http-origin-shield/internal/routing/domain"
)

type Handler struct{ Router *app.Router }

func (h Handler) Current(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.Router.Current())
}

func (h Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Routes []routing.Route `json:"routes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	v, err := h.Router.Publish(r.Context(), body.Routes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h Handler) Rollback(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.ParseInt(r.PathValue("version"), 10, 64)
	if err != nil {
		http.Error(w, "invalid version", http.StatusBadRequest)
		return
	}
	v, err := h.Router.Rollback(r.Context(), n)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(v)
}
