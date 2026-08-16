package store_test

import (
	"context"
	"errors"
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

func TestMemoryRepositoryClassifiesDuplicateBookingIDAsUnavailable(t *testing.T) {
	repository := store.NewMemoryRepository()
	start := time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC)
	booking := domain.Booking{
		ID:         "duplicate",
		CustomerID: "customer",
		Start:      start,
		End:        start.Add(time.Hour),
	}
	if err := repository.Save(context.Background(), booking); err != nil {
		t.Fatalf("save initial booking: %v", err)
	}

	duplicate := booking
	duplicate.Start = start.Add(2 * time.Hour)
	duplicate.End = duplicate.Start.Add(time.Hour)
	err := repository.Save(context.Background(), duplicate)
	if !errors.Is(err, domain.ErrSlotTaken) {
		t.Fatalf("expected duplicate booking ID to be unavailable, got %v", err)
	}
}
