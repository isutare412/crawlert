package ciwait

import (
	"testing"
	"time"
)

func Test_ciWait(t *testing.T) {
	const wait = 90 * time.Second

	start := time.Now()
	time.Sleep(wait)

	if elapsed := time.Since(start); elapsed < wait {
		t.Fatalf("waited %s, want at least %s", elapsed, wait)
	}
}
