package adapter

import (
	"container/list"
	"context"
	"sync"

	storage "github.com/enterprise-labs/http-origin-shield/internal/storage/domain"
)

type memoryItem struct {
	entry storage.Entry
	size  int64
}
type Memory struct {
	mu                      sync.Mutex
	maxBytes                int64
	bytes                   int64
	items                   map[string]*list.Element
	lru                     *list.List
	hits, misses, evictions uint64
}

func NewMemory(maxBytes int64) *Memory {
	return &Memory{maxBytes: maxBytes, items: make(map[string]*list.Element), lru: list.New()}
}

func (m *Memory) Get(ctx context.Context, key string) (storage.Entry, bool, error) {
	if err := ctx.Err(); err != nil {
		return storage.Entry{}, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	el, ok := m.items[key]
	if !ok {
		m.misses++
		return storage.Entry{}, false, nil
	}
	m.lru.MoveToFront(el)
	m.hits++
	return el.Value.(*memoryItem).entry.Clone(), true, nil
}

func (m *Memory) Put(ctx context.Context, e storage.Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clone := e.Clone()
	size := clone.Size()
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.items[e.Key]; ok {
		item := old.Value.(*memoryItem)
		m.bytes -= item.size
		m.lru.Remove(old)
		delete(m.items, e.Key)
	}
	if size > m.maxBytes {
		return nil
	}
	el := m.lru.PushFront(&memoryItem{entry: clone, size: size})
	m.items[e.Key] = el
	m.bytes += size
	for m.bytes > m.maxBytes {
		m.evictOldest()
	}
	return nil
}

func (m *Memory) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if el, ok := m.items[key]; ok {
		item := el.Value.(*memoryItem)
		m.bytes -= item.size
		m.lru.Remove(el)
		delete(m.items, key)
	}
	return nil
}

func (m *Memory) Keys(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.items))
	for key := range m.items {
		out = append(out, key)
	}
	return out, nil
}

func (m *Memory) Stats() storage.Stats {
	m.mu.Lock()
	defer m.mu.Unlock()
	return storage.Stats{Entries: len(m.items), Bytes: m.bytes, Hits: m.hits, Misses: m.misses, Evictions: m.evictions}
}
func (m *Memory) evictOldest() {
	el := m.lru.Back()
	if el == nil {
		return
	}
	item := el.Value.(*memoryItem)
	delete(m.items, item.entry.Key)
	m.bytes -= item.size
	m.lru.Remove(el)
	m.evictions++
}
