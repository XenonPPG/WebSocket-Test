package router

import (
	"context"
	"encoding/json"

	"github.com/gorilla/websocket"
)

type RCtx struct {
	Msg         Message
	ctx         context.Context
	Conn        *websocket.Conn
	writer      chan<- Message
	broadcaster chan<- Message
}

func (r *RCtx) writeDataToChannel(route string, data any, channel chan<- Message) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	msg := Message{
		Route:   route,
		Payload: jsonData,
	}

	select {
	case <-r.ctx.Done():
		return r.ctx.Err()
	case channel <- msg:
		return nil
	}
}

func (r *RCtx) SendTo(route string, data any) error {
	return r.writeDataToChannel(route, data, r.writer)
}

func (r *RCtx) Send(data any) error {
	return r.SendTo(r.Msg.Route, data)
}

func (r *RCtx) BroadcastTo(route string, data any) error {
	return r.writeDataToChannel(route, data, r.broadcaster)
}

func (r *RCtx) Broadcast(data any) error {
	return r.BroadcastTo(r.Msg.Route, data)
}

func ParseBody[T any](c RCtx) (T, error) {
	var t T
	err := json.Unmarshal(c.Msg.Payload, &t)

	return t, err
}
