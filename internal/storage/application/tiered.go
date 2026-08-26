package application

import (
	"context"
	"fmt"

	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
)

type Tiered struct {
	Memory       storage.Store
	Disk         storage.Store
	PromoteBytes int64
}

func (t *Tiered) Get(ctx context.Context, key string) (storage.Entry, bool, error) {
	if entry, ok, err := t.Memory.Get(ctx, key); err != nil || ok {
		return entry, ok, err
	}
	entry, ok, err := t.Disk.Get(ctx, key)
	if err != nil {
		return storage.Entry{}, false, fmt.Errorf("disk get: %w", err)
	}
	if ok && entry.Size() <= t.PromoteBytes {
		if err := t.Memory.Put(ctx, entry); err != nil {
			return storage.Entry{}, false, fmt.Errorf("promote entry: %w", err)
		}
	}
	return entry, ok, nil
}
func (t *Tiered) Put(ctx context.Context, e storage.Entry) error {
	if err := t.Disk.Put(ctx, e); err != nil {
		return fmt.Errorf("disk put: %w", err)
	}
	if e.Size() <= t.PromoteBytes {
		if err := t.Memory.Put(ctx, e); err != nil {
			return fmt.Errorf("memory put: %w", err)
		}
	}
	return nil
}
func (t *Tiered) Delete(ctx context.Context, key string) error {
	if err := t.Memory.Delete(ctx, key); err != nil {
		return err
	}
	if err := t.Disk.Delete(ctx, key); err != nil {
		return err
	}
	return nil
}
func (t *Tiered) Keys(ctx context.Context) ([]string, error) { return t.Disk.Keys(ctx) }
func (t *Tiered) Stats() storage.Stats {
	memory := t.Memory.Stats()
	disk := t.Disk.Stats()
	return storage.Stats{Entries: disk.Entries, Bytes: disk.Bytes, Hits: memory.Hits + disk.Hits, Misses: memory.Misses + disk.Misses, Evictions: memory.Evictions + disk.Evictions, Corruptions: disk.Corruptions}
}
