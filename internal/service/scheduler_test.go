package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/service"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/store"
)

func TestSchedulerRejectsOverlappingBooking(t *testing.T) {
	scheduler := service.NewScheduler(store.NewMemoryRepository(), func() time.Time {
		return time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC)
	})
	first := request("first", "2026-08-16T09:00:00Z", "2026-08-16T10:00:00Z")
	if _, err := scheduler.Submit(context.Background(), first); err != nil {
		t.Fatalf("submit first booking: %v", err)
	}

	_, err := scheduler.Submit(context.Background(), request("second", "2026-08-16T09:30:00Z", "2026-08-16T10:30:00Z"))
	if !errors.Is(err, domain.ErrSlotTaken) {
		t.Fatalf("expected overlap rejection, got %v", err)
	}
}

func TestSchedulerAddsChannelWithoutMutatingRequest(t *testing.T) {
	scheduler := service.NewScheduler(store.NewMemoryRepository(), time.Now)
	request := request("one", "2026-08-16T11:00:00Z", "2026-08-16T12:00:00Z")
	request.Attributes = nil

	if _, err := scheduler.Submit(context.Background(), request); err != nil {
		t.Fatalf("submit booking: %v", err)
	}
	if request.Attributes != nil {
		t.Fatalf("caller request was mutated: %#v", request.Attributes)
	}
}

func TestSchedulerReleasesOperationContextAfterListFailure(t *testing.T) {
	repository := &failingListStore{}
	scheduler := service.NewScheduler(repository, time.Now)

	if _, err := scheduler.Submit(context.Background(), request("failed-list", "2026-08-16T17:00:00Z", "2026-08-16T18:00:00Z")); err == nil {
		t.Fatal("expected list failure")
	}
	select {
	case <-repository.operationContext.Done():
	default:
		t.Fatal("operation context remained active after list failure")
	}
}

type failingListStore struct {
	operationContext context.Context
}

func (s *failingListStore) List(ctx context.Context, _, _ time.Time) ([]domain.Booking, error) {
	s.operationContext = ctx
	return nil, errors.New("inventory unavailable")
}

func (s *failingListStore) Save(context.Context, domain.Booking) error {
	return nil
}

func request(id, start, end string) domain.BookingRequest {
	startTime, _ := time.Parse(time.RFC3339, start)
	endTime, _ := time.Parse(time.RFC3339, end)
	return domain.BookingRequest{
		ID:         id,
		CustomerID: "customer-1",
		Start:      startTime,
		End:        endTime,
		Tags:       []string{"priority"},
	}
}
