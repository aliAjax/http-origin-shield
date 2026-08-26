package adapter

import (
	"context"
	"net/http"
	"testing"

	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
)

func TestDiskRestartRecovery(t *testing.T) {
	root := t.TempDir()
	disk, err := OpenDisk(root, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	entry := storage.Entry{Key: "key", BaseKey: "base", Header: http.Header{"Etag": []string{`"v1"`}}, Body: []byte("persistent")}
	if err := disk.Put(context.Background(), entry); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenDisk(root, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := reopened.Get(context.Background(), "key")
	if err != nil || !ok {
		t.Fatalf("get after restart: %v %v", ok, err)
	}
	if string(got.Body) != "persistent" {
		t.Fatalf("unexpected body %q", got.Body)
	}
}
