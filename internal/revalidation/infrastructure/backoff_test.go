package infrastructure

import "testing"

func TestDelayClampsAttempt(t *testing.T) {
	if Delay(9) != Delay(8) {
		t.Fatal("attempt above 8 should clamp to 8")
	}
	if Delay(-1) != Delay(0) {
		t.Fatal("negative attempt should clamp to 0")
	}
}
