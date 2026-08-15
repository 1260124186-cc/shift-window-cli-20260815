package domain

import "time"

type Booking struct {
	ID         string
	CustomerID string
	Start      time.Time
	End        time.Time
	Tags       []string
	Attributes map[string]string
	CreatedAt  time.Time
}

func NewBooking(request BookingRequest, now time.Time) Booking {
	return Booking{
		ID:         request.ID,
		CustomerID: request.CustomerID,
		Start:      request.Start,
		End:        request.End,
		Tags:       append([]string(nil), request.Tags...),
		Attributes: cloneAttributes(request.Attributes),
		CreatedAt:  now.UTC(),
	}
}

func (b Booking) Clone() Booking {
	b.Tags = append([]string(nil), b.Tags...)
	b.Attributes = cloneAttributes(b.Attributes)
	return b
}
