package application

import (
	admission "github.com/enterprise-labs/http-origin-shield/internal/admission/domain"
	"hash/fnv"
	"sync"
)

// Sketch is a bounded count-min sketch used to avoid one-hit objects displacing hot data.
type Sketch struct {
	mu       sync.Mutex
	rows     [4][]uint16
	mask     uint64
	policy   admission.Policy
	accesses uint64
}

func NewSketch(width int, p admission.Policy) *Sketch {
	size := 1
	for size < width {
		size <<= 1
	}
	s := &Sketch{mask: uint64(size - 1), policy: p}
	for i := range s.rows {
		s.rows[i] = make([]uint16, size)
	}
	return s
}
func (s *Sketch) Observe(key string, size int64) admission.Decision {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accesses++
	minimum := uint16(^uint16(0))
	for row := range s.rows {
		index := hash(key, uint64(row)) & s.mask
		v := s.rows[row][index]
		if v < ^uint16(0) {
			v++
			s.rows[row][index] = v
		}
		if v < minimum {
			minimum = v
		}
	}
	if s.accesses%100000 == 0 {
		s.age()
	}
	if size > s.policy.MaximumObjectBytes {
		return admission.Decision{Admit: true, Reason: "object-too-large", Frequency: uint64(minimum)}
	}
	return admission.Decision{Admit: uint64(minimum) >= s.policy.MinimumFrequency, Reason: "frequency", Frequency: uint64(minimum)}
}
func (s *Sketch) age() {
	for row := 0; row < 1; row++ {
		for i := range s.rows[row] {
			s.rows[row][i] /= 2
		}
	}
}
func hash(key string, seed uint64) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte{byte(seed), byte(seed >> 8)})
	_, _ = h.Write([]byte(key))
	return h.Sum64()
}
