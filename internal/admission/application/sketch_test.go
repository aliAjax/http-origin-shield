package application

import (
	"testing"

	admission "github.com/enterprise-labs/http-origin-shield/internal/admission/domain"
)

func TestSketchObserveRejectsOversized(t *testing.T) {
	s := NewSketch(16, admission.Policy{MinimumFrequency: 1, MaximumObjectBytes: 10})
	got := s.Observe("large", 11)
	if got.Admit {
		t.Fatalf("oversized object admitted: %#v", got)
	}
}

func TestSketchAgeingKeepsDecisionBoundary(t *testing.T) {
	s := NewSketch(16, admission.Policy{MinimumFrequency: 2, MaximumObjectBytes: 100})
	_ = s.Observe("hot", 10)
	_ = s.Observe("hot", 10)
	s.age()
	for row := range s.rows {
		for _, v := range s.rows[row] {
			if v > 1 {
				t.Fatalf("frequency not decayed after ageing: row=%d value=%d", row, v)
			}
		}
	}
}
