package pubsub

import "encoding/json"

// UserDelivery is a message addressed to one user's connected clients.
type UserDelivery struct {
	UserID  int64           `json:"user_id"`
	Payload json.RawMessage `json:"payload"`
}
