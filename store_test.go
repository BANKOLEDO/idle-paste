package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func testStore(t *testing.T) *store {
	t.Helper()
	pastes, err := openStore(t.TempDir() + `\test.db`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pastes.close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	})
	return pastes
}

func TestOpenPasteRefreshesIdleExpiry(t *testing.T) {
	pastes := testStore(t)
	id, err := pastes.create("hello", time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	var before int64
	if err := pastes.db.QueryRow(`SELECT expires_at FROM pastes WHERE id = ?`, id).Scan(&before); err != nil {
		t.Fatal(err)
	}

	view, err := pastes.open(id)
	if err != nil {
		t.Fatal(err)
	}
	if view.Body != "hello" || view.State != "watched" {
		t.Fatalf("open() = %+v, want watched paste with body", view)
	}
	if view.ExpiresAt.UnixMilli() <= before {
		t.Fatalf("read did not extend expiry: before=%d after=%d", before, view.ExpiresAt.UnixMilli())
	}

	time.Sleep(10 * time.Millisecond)
	refreshed, err := pastes.heartbeat(id)
	if err != nil {
		t.Fatal(err)
	}
	if !refreshed.After(view.ExpiresAt) {
		t.Fatalf("heartbeat expiry %v should be later than read expiry %v", refreshed, view.ExpiresAt)
	}
}

func TestBurnPasteIsReturnedOnceAndThenGone(t *testing.T) {
	pastes := testStore(t)
	id, err := pastes.create("one-time secret", time.Hour, true)
	if err != nil {
		t.Fatal(err)
	}

	first, err := pastes.open(id)
	if err != nil {
		t.Fatal(err)
	}
	if first.Body != "one-time secret" {
		t.Fatalf("first read body = %q", first.Body)
	}
	second, err := pastes.open(id)
	if err != nil {
		t.Fatal(err)
	}
	if second.State != "burnt" || second.Body != "" || second.Reason == "" {
		t.Fatalf("second read = %+v, want a burned tombstone", second)
	}
	var body string
	if err := pastes.db.QueryRow(`SELECT body FROM pastes WHERE id = ?`, id).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if body != "" {
		t.Fatalf("burned paste body remains in database: %q", body)
	}
}

func TestConcurrentBurnReadsReturnBodyOnlyOnce(t *testing.T) {
	pastes := testStore(t)
	id, err := pastes.create("single delivery", time.Hour, true)
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		view pasteView
		err  error
	}
	results := make(chan result, 2)
	var readers sync.WaitGroup
	for range 2 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			view, err := pastes.open(id)
			results <- result{view: view, err: err}
		}()
	}
	readers.Wait()
	close(results)

	delivered := 0
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.view.Body == "single delivery" {
			delivered++
		} else if result.view.State != "burnt" {
			t.Fatalf("second reader got unexpected state: %+v", result.view)
		}
	}
	if delivered != 1 {
		t.Fatalf("body delivered %d times, want exactly once", delivered)
	}
}

func TestExpiredPasteLeavesHonestTombstone(t *testing.T) {
	pastes := testStore(t)
	id, err := pastes.create("old", time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pastes.db.Exec(`UPDATE pastes SET expires_at = ? WHERE id = ?`, time.Now().Add(-time.Second).UnixMilli(), id); err != nil {
		t.Fatal(err)
	}

	view, err := pastes.open(id)
	if err != nil {
		t.Fatal(err)
	}
	if view.State != "expired" || view.Body != "" || view.Reason == "" {
		t.Fatalf("expired paste = %+v, want an expired tombstone", view)
	}
	if _, err := pastes.heartbeat(id); !errors.Is(err, errPasteGone) {
		t.Fatalf("heartbeat error = %v, want errPasteGone", err)
	}
}
