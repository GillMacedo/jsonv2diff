// Package shop is a made-up order API, written the way many Go services were
// written for encoding/json. jsonv2diff finds what changes under
// encoding/json/v2. The fixed package is the same type after the fixes.
package shop

import "time"

// Order is the body of POST /orders and of the order webhook.
type Order struct {
	ID        string            `json:"id"`
	Customer  Customer          `json:"customer"`
	Items     []Item            `json:"items"`
	Coupons   []string          `json:"coupons"`
	Gift      bool              `json:"gift,omitempty"`
	Note      string            `json:"note,omitempty"`
	Metadata  map[string]string `json:"metadata"`
	HoldFor   time.Duration     `json:"hold_for"`
	CreatedAt time.Time         `json:"created_at"`
}

// Customer has no json tags, so its JSON names are the Go field names.
type Customer struct {
	ID    int64
	Email string
}

// Item is one order line.
type Item struct {
	SKU        string `json:"sku"`
	Quantity   int    `json:"quantity,omitempty"`
	PriceCents int64  `json:"price_cents,string"`
}
