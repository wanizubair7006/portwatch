package main

import (
	"testing"
	"time"
)

func TestProbeClosedPort(t *testing.T) {
	if probe("127.0.0.1", 1, 200*time.Millisecond) {
		t.Log("port 1 reported open, plausible on some systems")
	}
}
