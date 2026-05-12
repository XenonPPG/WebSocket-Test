package router

import "encoding/json"

type Message struct {
	Route   string          `json:"route"`
	Payload json.RawMessage `json:"payload"`
}
