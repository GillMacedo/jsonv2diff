// Package fixed is examples/shop after the changes jsonv2diff suggests.
// It encodes and decodes the same way under encoding/json and under
// encoding/json/v2 called with json.FormatDurationAsNano(true),
// jsonv2.Deterministic(true) and jsontext.EscapeForHTML(true).
package fixed

import "time"

// Order is the body of POST /orders and of the order webhook.
type Order struct {
	ID        string            `json:"id"`
	Customer  Customer          `json:"customer"`
	Items     []Item            `json:"items"`
	Coupons   []string          `json:"coupons,omitempty"`
	Gift      bool              `json:"gift,omitzero"`
	Note      string            `json:"note,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	HoldFor   time.Duration     `json:"hold_for"`
	CreatedAt time.Time         `json:"created_at"`
}

// Customer matches the names the API clients send (id, email) and the
// names the webhook senders send (ID, Email).
type Customer struct {
	ID    int64  `json:"id,case:ignore"`
	Email string `json:"email,case:ignore"`
}

// Item is one order line.
type Item struct {
	SKU        string `json:"sku"`
	Quantity   int    `json:"quantity,omitzero"`
	PriceCents int64  `json:"price_cents,string"`
}
