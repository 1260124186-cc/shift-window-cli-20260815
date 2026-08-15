package domain_test

import (
	"testing"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
)

func TestNewBookingDetachesAttributesFromCaller(t *testing.T) {
	request := domain.BookingRequest{
		ID:         "booking-1",
		CustomerID: "customer-1",
		Start:      time.Date(2026, 8, 16, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, 8, 16, 10, 0, 0, 0, time.UTC),
		Attributes: map[string]string{"note": "original"},
	}

	booking := domain.NewBooking(request, time.Now())
	request.Attributes["note"] = "changed"

	if booking.Attributes["note"] != "original" {
		t.Fatalf("booking attributes changed with caller data: %#v", booking.Attributes)
	}
}
