package transport_test

import (
	"strings"
	"testing"

	"github.com/1260124186-cc/shift-window-cli-20260815/internal/transport"
)

func TestDecodeRequestRejectsUnknownFields(t *testing.T) {
	_, err := transport.DecodeRequest(strings.NewReader(`{
		"id":"one",
		"customer_id":"customer",
		"start":"2026-08-16T09:00:00Z",
		"end":"2026-08-16T10:00:00Z",
		"unexpected":true
	}`))
	if err == nil {
		t.Fatal("expected unknown field error")
	}
}
