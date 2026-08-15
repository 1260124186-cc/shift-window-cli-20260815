package domain

import (
	"sort"
	"time"
)

func Overlaps(start, end time.Time, booking Booking) bool {
	return start.Before(booking.End) && booking.Start.Before(end)
}

func SortBookings(bookings []Booking) {
	sort.Slice(bookings, func(i, j int) bool {
		return bookings[i].Start.Before(bookings[j].Start)
	})
}
