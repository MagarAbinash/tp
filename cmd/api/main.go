package main

import (
	"centroid-pricing/internal/fix"
	"centroid-pricing/internal/server"
	"centroid-pricing/internal/ws"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

var (
	fixApp *fix.PricingApplication
)

func gracefulShutdown(fiberServer *server.FiberServer, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")

	if fixApp != nil {
		fixApp.Initiator.Stop()
	}
	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fiberServer.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

func main() {
	fixApp = fix.NewFixApp()

	fiberServer := server.New()

	hub := ws.NewHub()
	go hub.Run()

	fiberServer.RegisterFiberRoutes(hub)

	fixApp.WSHub = hub

	go func() {
		err := fixApp.StartFIX()
		if err != nil {
			log.Fatalf("Failed to start FIX session: %v", err)
		}
		ws.SubscribeToSymbol = fixApp.SubscribeToMarketData
		ws.SymbolUnsubscribeFunc = fixApp.UnsubscribeFromMarketData
	}()

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	go func() {
		port, _ := strconv.Atoi(os.Getenv("PORT"))
		err := fiberServer.Listen(fmt.Sprintf(":%d", port))
		if err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	// Run graceful shutdown in a separate goroutine
	go gracefulShutdown(fiberServer, done)

	// Wait for the graceful shutdown to complete
	<-done
	log.Println("Graceful shutdown complete.")
}
