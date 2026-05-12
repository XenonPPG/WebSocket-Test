package controllers

import "websockettest/internal/router"

func HealthCheck(c router.RCtx) error {
	return c.Send(true)
}
