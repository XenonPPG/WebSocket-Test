package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"websockettest/internal/controllers"
	"websockettest/internal/initializers"
	"websockettest/internal/router"
)

func main() {
	config, err := initializers.LoadConfig()
	if err != nil {
		panic(err)
	}
	log.Printf("Loaded config: %+v\n", *config)

	// init websocket
	connCh := initializers.InitWebsocket("/ws", "8080")

	wsRouter := router.NewRouter()

	// for graceful exit
	exit := make(chan os.Signal, 1)
	signal.Notify(exit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-exit
		wsRouter.Cancel()
		log.Println("Exiting...")
	}()

	// routes
	wsRouter.NewRoute("/health", controllers.HealthCheck)
	wsRouter.NewRoute("/join", controllers.Join)
	wsRouter.NewRoute("/leave", controllers.Leave)
	wsRouter.NewRoute("/player/move", controllers.MovePlayer)
	wsRouter.Serve(connCh)
}
