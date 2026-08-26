package application

import "testing"

func TestParseCacheControlRejectsNegativeMaxAge(t *testing.T) {
	if _, err := ParseCacheControl([]string{"max-age=-1"}); err == nil {
		t.Fatal("negative max-age should be rejected")
	}
}
