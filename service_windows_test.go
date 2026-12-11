// Copyright 2015 Daniel Theophanes.
// Use of this source code is governed by a zlib-style
// license that can be found in the LICENSE file.

package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/svc"
)

func TestTimeout(t *testing.T) {
	stopSpan := getStopTimeout()
	t.Log("Max Stop Duration", stopSpan)
}

func TestWaitForStoppedReturnsWhenTheServiceStops(t *testing.T) {
	calls := 0
	query := func() (svc.Status, error) {
		calls++
		if calls < 3 {
			return svc.Status{State: svc.StopPending}, nil
		}
		return svc.Status{State: svc.Stopped}, nil
	}
	if err := waitForStopped(svc.Status{State: svc.StopPending}, query, time.Second, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("queried %d times, want 3", calls)
	}
}

func TestWaitForStoppedIsDoneWhenAlreadyStopped(t *testing.T) {
	query := func() (svc.Status, error) { t.Fatal("no query is needed"); return svc.Status{}, nil }
	if err := waitForStopped(svc.Status{State: svc.Stopped}, query, time.Second, time.Millisecond); err != nil {
		t.Fatal(err)
	}
}

// A service that never stops used to keep the caller waiting for ever: the break of the
// timeout case only left the select.
func TestWaitForStoppedGivesUpWhenTheServiceDoesNotStop(t *testing.T) {
	query := func() (svc.Status, error) { return svc.Status{State: svc.StopPending}, nil }
	start := time.Now()
	err := waitForStopped(svc.Status{State: svc.Running}, query, 100*time.Millisecond, 5*time.Millisecond)
	if err == nil {
		t.Fatal("want an error")
	}
	if !strings.Contains(err.Error(), "did not stop within 100ms") || !strings.Contains(err.Error(), "stop pending") {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("took %s", elapsed)
	}
}

func TestWaitForStoppedReturnsAQueryError(t *testing.T) {
	boom := errors.New("boom")
	query := func() (svc.Status, error) { return svc.Status{}, boom }
	if err := waitForStopped(svc.Status{State: svc.Running}, query, time.Second, time.Millisecond); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func TestStopWaitTimeoutUsesTheLongerOfWindowsAndTheOption(t *testing.T) {
	windows := getStopTimeout()
	ws := &windowsService{Config: &Config{Option: KeyValue{}}}
	if got := ws.stopWaitTimeout(); got != windows {
		t.Fatalf("no option: got %s, want %s", got, windows)
	}
	ws.Option[StopTimeout] = (windows + 100*time.Second).String()
	if got := ws.stopWaitTimeout(); got != windows+100*time.Second {
		t.Fatalf("longer option: got %s", got)
	}
	ws.Option[StopTimeout] = "1ms"
	if got := ws.stopWaitTimeout(); got != windows {
		t.Fatalf("shorter option must not shorten the wait: got %s", got)
	}
	ws.Option[StopTimeout] = "not a duration"
	if got := ws.stopWaitTimeout(); got != windows {
		t.Fatalf("bad option: got %s", got)
	}
}
