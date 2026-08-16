package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	bookings map[string]domain.Booking
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{bookings: make(map[string]domain.Booking)}
}

func (r *MemoryRepository) List(ctx context.Context, start, end time.Time) ([]domain.Booking, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	bookings := make([]domain.Booking, 0, len(r.bookings))
	for _, booking := range r.bookings {
		if domain.Overlaps(start, end, booking) {
			bookings = append(bookings, booking.Clone())
		}
	}
	domain.SortBookings(bookings)
	return bookings, nil
}

func (r *MemoryRepository) Save(ctx context.Context, booking domain.Booking) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.bookings[booking.ID]; exists {
		return fmt.Errorf("%w: booking ID already exists: %s", domain.ErrSlotTaken, booking.ID)
	}
	r.bookings[booking.ID] = booking.Clone()
	return nil
}
