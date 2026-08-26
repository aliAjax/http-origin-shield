package adapter

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSONSetsStatusBeforeBody(t *testing.T) {
	w := httptest.NewRecorder()
	writeJSON(w, http.StatusCreated, map[string]int{"version": 1})
	if w.Code != http.StatusCreated {
		t.Fatalf("writeJSON should preserve status, got %d", w.Code)
	}
}
