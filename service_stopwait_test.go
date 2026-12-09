package service

import "testing"

func TestStopWaitSeconds(t *testing.T) {
	for in, want := range map[string]int{
		"":        30,
		"180s":    180,
		"3m":      180,
		"1500ms":  2,
		"0s":      30,
		"-5s":     30,
		"garbage": 30,
	} {
		if got := stopWaitSeconds(in); got != want {
			t.Errorf("stopWaitSeconds(%q) = %d, want %d", in, got, want)
		}
	}
}
