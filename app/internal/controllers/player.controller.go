package controllers

import (
	"websockettest/internal/dto"
	"websockettest/internal/router"
)

func MovePlayer(c router.RCtx) error {
	move, err := router.ParseBody[dto.Move](c)
	if err != nil {
		return err
	}

	if move.X >= field.SizeX || move.Y >= field.SizeY || move.X < 0 || move.Y < 0 {
		return nil
	}
	for _, p := range field.GetPlayers() {
		if p.X == move.X && p.Y == move.Y {
			return nil
		}
	}
	player := field.GetPlayer(c.Conn)
	player.X = move.X
	player.Y = move.Y

	field.SetPlayer(c.Conn, player)

	return c.Broadcast(map[string]any{
		"field":   field,
		"players": field.GetPlayers(),
	})
}
