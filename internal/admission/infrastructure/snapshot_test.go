package infrastructure

import "testing"

func TestSaveReturnsErrorOnInvalidPath(t *testing.T) {
	if err := Save("/no/such/dir/snapshot.json", map[string]any{"x": 1}); err == nil {
		t.Fatal("expected write error")
	}
}
