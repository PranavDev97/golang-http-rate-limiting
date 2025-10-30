package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/PranavDev97/golang-http-rate-limiting/routes"
)

func main() {
	routes.Init()

	server := http.Server{
		Addr: ":8080",
	}

	go func() {
		server.ListenAndServe()
	}()
	fmt.Println("Server started on port 8080")
	fmt.Println("Try calling : curl 'localhost:8080/trigger_rate_limit' , to see how the rate limit implementation works")

	gracefulHandle(&server)
}

func gracefulHandle(server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Shutdown signal received. Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println("Error shutting down server: ", err)
	} else {
		log.Println("Server successfully shut down")
	}
}
