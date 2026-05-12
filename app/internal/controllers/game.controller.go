package controllers

import (
	"websockettest/internal/models"
	"websockettest/internal/router"
)

var field *models.Field
var userCounter = 0

func Join(c router.RCtx) error {
	if field == nil {
		field = models.NewField()
	}

	player := models.Player{
		Id: userCounter,
		X:  5,
		Y:  5,
	}
	userCounter++

	field.CreatePlayer(c.Conn, player)

	return c.Broadcast(map[string]any{
		"field":   field,
		"players": field.GetPlayers(),
		"self":    player,
	})
}

func Leave(c router.RCtx) error {
	field.DeletePlayer(c.Conn)

	return c.Broadcast(map[string]any{
		"field":   field,
		"players": field.GetPlayers(),
	})
}
