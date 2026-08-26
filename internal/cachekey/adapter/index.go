package adapter

import "sync"

type VaryIndex struct {
	mu     sync.RWMutex
	fields map[string][]string
}

func NewVaryIndex() *VaryIndex { return &VaryIndex{fields: make(map[string][]string)} }
func (i *VaryIndex) Get(base string) []string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return append([]string(nil), i.fields[base]...)
}
func (i *VaryIndex) Set(base string, fields []string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.fields[base] = append([]string(nil), fields...)
}
func (i *VaryIndex) Delete(base string) { i.mu.Lock(); defer i.mu.Unlock(); delete(i.fields, base) }
