package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/domain"
	"github.com/1260124186-cc/shift-window-cli-20260815/internal/service"
)

type requestDocument struct {
	ID         string            `json:"id"`
	CustomerID string            `json:"customer_id"`
	Start      string            `json:"start"`
	End        string            `json:"end"`
	Tags       []string          `json:"tags"`
	Attributes map[string]string `json:"attributes"`
}

func DecodeRequest(reader io.Reader) (domain.BookingRequest, error) {
	var document requestDocument
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return domain.BookingRequest{}, err
	}

	start, err := time.Parse(time.RFC3339, document.Start)
	if err != nil {
		return domain.BookingRequest{}, fmt.Errorf("parse start: %w", err)
	}
	end, err := time.Parse(time.RFC3339, document.End)
	if err != nil {
		return domain.BookingRequest{}, fmt.Errorf("parse end: %w", err)
	}
	return domain.BookingRequest{
		ID:         document.ID,
		CustomerID: document.CustomerID,
		Start:      start,
		End:        end,
		Tags:       document.Tags,
		Attributes: document.Attributes,
	}, nil
}

func EncodeConfirmation(writer io.Writer, confirmation service.Confirmation) error {
	return json.NewEncoder(writer).Encode(struct {
		ID        string    `json:"id"`
		Start     time.Time `json:"start"`
		End       time.Time `json:"end"`
		CreatedAt time.Time `json:"created_at"`
	}{
		ID:        confirmation.ID,
		Start:     confirmation.Start,
		End:       confirmation.End,
		CreatedAt: confirmation.CreatedAt,
	})
}
