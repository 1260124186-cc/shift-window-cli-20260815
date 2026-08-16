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
	attributes := cloneAttributes(request.Attributes)
	// 即使请求未提供扩展属性，也要注入渠道标记，这里先初始化再赋值以避免写入 nil map。
	if attributes == nil {
		attributes = make(map[string]string)
	}
	attributes["channel"] = "cli"
	return Booking{
		ID:         request.ID,
		CustomerID: request.CustomerID,
		Start:      request.Start,
		End:        request.End,
		Tags:       append([]string(nil), request.Tags...),
		Attributes: attributes,
		CreatedAt:  now.UTC(),
	}
}

func (b Booking) Clone() Booking {
	b.Tags = append([]string(nil), b.Tags...)
	b.Attributes = cloneAttributes(b.Attributes)
	return b
}
