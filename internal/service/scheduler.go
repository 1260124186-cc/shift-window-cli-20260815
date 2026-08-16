package service

import (
	"context"
	"fmt"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
)

type BookingStore interface {
	List(context.Context, time.Time, time.Time) ([]domain.Booking, error)
	Save(context.Context, domain.Booking) error
}

type Scheduler struct {
	store BookingStore
	now   func() time.Time
}

type Confirmation struct {
	ID        string
	Start     time.Time
	End       time.Time
	CreatedAt time.Time
}

func NewScheduler(store BookingStore, now func() time.Time) *Scheduler {
	return &Scheduler{store: store, now: now}
}

func (s *Scheduler) Submit(ctx context.Context, request domain.BookingRequest) (Confirmation, error) {
	request = request.Normalize()
	if err := request.Validate(); err != nil {
		return Confirmation{}, err
	}

	existing, err := s.store.List(ctx, request.Start, request.End)
	if err != nil {
		return Confirmation{}, fmt.Errorf("list active bookings: %w", err)
	}
	for _, booking := range existing {
		if domain.Overlaps(request.Start, request.End, booking) {
			return Confirmation{}, domain.ErrSlotTaken
		}
	}

	attributes := make(map[string]string, len(request.Attributes)+1)
	for key, value := range request.Attributes {
		attributes[key] = value
	}
	attributes["channel"] = "cli"
	request.Attributes = attributes
	booking := domain.NewBooking(request, s.now())
	if err := s.store.Save(ctx, booking); err != nil {
		return Confirmation{}, fmt.Errorf("save booking: %w", err)
	}
	return Confirmation{
		ID:        booking.ID,
		Start:     booking.Start,
		End:       booking.End,
		CreatedAt: booking.CreatedAt,
	}, nil
}
