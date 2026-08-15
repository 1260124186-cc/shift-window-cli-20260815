package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/store"
)

func TestMemoryRepositoryReturnsDetachedBookings(t *testing.T) {
	repository := store.NewMemoryRepository()
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	booking := domain.Booking{
		ID:         "one",
		CustomerID: "customer",
		Start:      start,
		End:        start.Add(time.Hour),
		Tags:       []string{"early"},
		Attributes: map[string]string{"channel": "cli"},
	}
	if err := repository.Save(context.Background(), booking); err != nil {
		t.Fatalf("save booking: %v", err)
	}

	bookings, err := repository.List(context.Background(), start, start.Add(time.Hour))
	if err != nil {
		t.Fatalf("list bookings: %v", err)
	}
	bookings[0].Tags[0] = "changed"
	bookings[0].Attributes["channel"] = "changed"

	again, err := repository.List(context.Background(), start, start.Add(time.Hour))
	if err != nil {
		t.Fatalf("list detached bookings: %v", err)
	}
	if again[0].Tags[0] != "early" || again[0].Attributes["channel"] != "cli" {
		t.Fatalf("repository state leaked through list: %#v", again[0])
	}
}

func TestMemoryRepositoryReleasesReadLockAfterCancelledList(t *testing.T) {
	repository := store.NewMemoryRepository()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Date(2026, 8, 16, 16, 0, 0, 0, time.UTC)

	if _, err := repository.List(ctx, start, start.Add(time.Hour)); err == nil {
		t.Fatal("expected cancelled list error")
	}

	done := make(chan struct{})
	go func() {
		_ = repository.Save(context.Background(), domain.Booking{
			ID:         "after-cancel",
			CustomerID: "customer",
			Start:      start,
			End:        start.Add(time.Hour),
		})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("cancelled list left the repository read lock held")
	}
}
