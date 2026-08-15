package domain

import (
	"fmt"
	"strings"
	"time"
)

type BookingRequest struct {
	ID         string
	CustomerID string
	Start      time.Time
	End        time.Time
	Tags       []string
	Attributes map[string]string
}

func (r BookingRequest) Normalize() BookingRequest {
	r.ID = strings.TrimSpace(r.ID)
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.Tags = normalizeTags(r.Tags)
	r.Attributes = cloneAttributes(r.Attributes)
	if r.Attributes == nil {
		r.Attributes = make(map[string]string)
	}
	return r
}

func (r BookingRequest) Validate() error {
	if r.ID == "" || r.CustomerID == "" {
		return fmt.Errorf("%w: booking and customer IDs are required", ErrInvalidRequest)
	}
	if !r.Start.Before(r.End) {
		return fmt.Errorf("%w: start must be before end", ErrInvalidRequest)
	}
	if r.End.Sub(r.Start) > 8*time.Hour {
		return fmt.Errorf("%w: booking windows may not exceed eight hours", ErrInvalidRequest)
	}
	return nil
}

func normalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		if trimmed := strings.TrimSpace(tag); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func cloneAttributes(attributes map[string]string) map[string]string {
	if attributes == nil {
		return nil
	}
	clone := make(map[string]string, len(attributes))
	for key, value := range attributes {
		clone[key] = value
	}
	return clone
}
