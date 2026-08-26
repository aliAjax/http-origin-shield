package adapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	keyinfra "github.com/enterprise-labs/http-origin-shield/internal/cachekey/infrastructure"
	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
)

type diskRecord struct {
	Entry    storage.Entry `json:"entry"`
	BodyFile string        `json:"body_file"`
	Checksum string        `json:"checksum"`
}
type diskIndex struct {
	record   diskRecord
	size     int64
	accessed time.Time
}
type Disk struct {
	mu                                   sync.Mutex
	root                                 string
	maxBytes                             int64
	bytes                                int64
	items                                map[string]diskIndex
	hits, misses, evictions, corruptions uint64
}

func OpenDisk(root string, maxBytes int64) (*Disk, error) {
	if err := os.MkdirAll(filepath.Join(root, "objects"), 0o750); err != nil {
		return nil, fmt.Errorf("create disk cache: %w", err)
	}
	d := &Disk{root: root, maxBytes: maxBytes, items: make(map[string]diskIndex)}
	if err := d.recover(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Disk) recover() error {
	return filepath.WalkDir(d.root, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if de.IsDir() || filepath.Ext(path) != ".meta" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var rec diskRecord
		if json.Unmarshal(data, &rec) != nil || rec.Entry.Key == "" {
			d.corruptions++
			return nil
		}
		bodyPath := filepath.Join(d.root, "objects", rec.BodyFile)
		info, err := os.Stat(bodyPath)
		if err != nil {
			d.corruptions++
			return nil
		}
		d.items[rec.Entry.Key] = diskIndex{record: rec, size: info.Size(), accessed: info.ModTime()}
		d.bytes += info.Size()
		return nil
	})
}

func (d *Disk) Get(ctx context.Context, key string) (storage.Entry, bool, error) {
	if err := ctx.Err(); err != nil {
		return storage.Entry{}, false, err
	}
	d.mu.Lock()
	idx, ok := d.items[key]
	if !ok {
		d.misses++
		d.mu.Unlock()
		return storage.Entry{}, false, nil
	}
	d.mu.Unlock()
	body, err := os.ReadFile(filepath.Join(d.root, "objects", idx.record.BodyFile))
	if err != nil {
		return storage.Entry{}, false, fmt.Errorf("read cached body: %w", err)
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != idx.record.Checksum {
		d.mu.Lock()
		d.corruptions++
		delete(d.items, key)
		d.bytes -= idx.size
		d.mu.Unlock()
		return storage.Entry{}, false, nil
	}
	entry := idx.record.Entry.Clone()
	entry.Body = body
	d.mu.Lock()
	idx.accessed = time.Now().UTC()
	d.items[key] = idx
	d.hits++
	d.mu.Unlock()
	return entry, true, nil
}

func (d *Disk) Put(ctx context.Context, e storage.Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	sum := sha256.Sum256(e.Body)
	checksum := hex.EncodeToString(sum[:])
	digest := keyinfra.Digest(e.Key)
	bodyName := digest + ".body"
	bodyPath := filepath.Join(d.root, "objects", bodyName)
	metaPath := filepath.Join(d.root, "objects", digest+".meta")
	tmpBody := bodyPath + ".tmp"
	if err := os.WriteFile(tmpBody, e.Body, 0o600); err != nil {
		return fmt.Errorf("write body temp: %w", err)
	}
	if err := os.Rename(tmpBody, bodyPath); err != nil {
		return fmt.Errorf("commit body: %w", err)
	}
	meta := e.Clone()
	meta.Body = nil
	meta.Checksum = checksum
	rec := diskRecord{Entry: meta, BodyFile: bodyName, Checksum: checksum}
	encoded, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode metadata: %w", err)
	}
	tmpMeta := metaPath + ".tmp"
	if err := os.WriteFile(tmpMeta, encoded, 0o600); err != nil {
		return fmt.Errorf("write metadata: %w", err)
	}
	if err := os.Rename(tmpMeta, metaPath); err != nil {
		return fmt.Errorf("commit metadata: %w", err)
	}
	d.mu.Lock()
	if old, ok := d.items[e.Key]; ok {
		d.bytes -= old.size
	}
	d.items[e.Key] = diskIndex{record: rec, size: int64(len(e.Body)), accessed: time.Now().UTC()}
	d.bytes += int64(len(e.Body))
	d.evictLocked()
	d.mu.Unlock()
	return nil
}

func (d *Disk) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	idx, ok := d.items[key]
	if ok {
		delete(d.items, key)
		d.bytes -= idx.size
	}
	d.mu.Unlock()
	if !ok {
		return nil
	}
	digest := keyinfra.Digest(key)
	for _, ext := range []string{".body", ".meta"} {
		if err := os.Remove(filepath.Join(d.root, "objects", digest+ext)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("delete %s: %w", ext, err)
		}
	}
	return nil
}

func (d *Disk) Keys(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, 0, len(d.items))
	for key := range d.items {
		out = append(out, key)
	}
	sort.Strings(out)
	return out, nil
}
func (d *Disk) Stats() storage.Stats {
	d.mu.Lock()
	defer d.mu.Unlock()
	return storage.Stats{Entries: len(d.items), Bytes: d.bytes, Hits: d.hits, Misses: d.misses, Evictions: d.evictions, Corruptions: d.corruptions}
}
func (d *Disk) evictLocked() {
	if d.bytes <= d.maxBytes {
		return
	}
	type candidate struct {
		key   string
		index diskIndex
	}
	all := make([]candidate, 0, len(d.items))
	for key, index := range d.items {
		all = append(all, candidate{key, index})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].index.accessed.Before(all[j].index.accessed) })
	for _, c := range all {
		if d.bytes <= d.maxBytes {
			break
		}
		delete(d.items, c.key)
		d.bytes -= c.index.size
		digest := keyinfra.Digest(c.key)
		_ = os.Remove(filepath.Join(d.root, "objects", digest+".body"))
		_ = os.Remove(filepath.Join(d.root, "objects", digest+".meta"))
		d.evictions++
	}
}
