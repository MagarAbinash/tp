package main

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/fix"
	"centroid-pricing/internal/scheduler"
	"centroid-pricing/internal/server"
	"centroid-pricing/internal/worker"
	"centroid-pricing/internal/ws"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "centroid-pricing/docs"

	_ "github.com/joho/godotenv/autoload"
)

const (
	DefaultPort     = 8080
	ShutdownTimeout = 5 * time.Second
	FixStartTimeout = 10 * time.Second
)

var (
	fixApp         *fix.PricingApplication
	hub            *ws.Hub
	cacheScheduler *scheduler.CacheRefreshScheduler
)

func gracefulShutdown(fiberServer *server.FiberServer, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")

	// Shutdown Hub first to stop accepting new messages
	if hub != nil {
		hub.Shutdown()
	}

	// Stop cache refresh scheduler
	if cacheScheduler != nil {
		cacheScheduler.Stop()
	}

	// Stop FIX session
	if fixApp != nil && fixApp.Initiator != nil {
		fixApp.Initiator.Stop()
	}

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := fiberServer.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

// prePopulateCache loads symbols and categories from database into Redis cache at startup
func prePopulateCache(s *server.FiberServer) {
	ctx := context.Background()

	// Load and cache symbols
	symbols, err := s.DB.GetSymbols()
	if err != nil {
		log.Printf("[Cache] Warning: Failed to load symbols from DB: %v", err)
	} else if len(symbols) > 0 {
		if err := s.Cache.SetAllSymbols(ctx, symbols); err != nil {
			log.Printf("[Cache] Warning: Failed to cache symbols: %v", err)
		} else {
			log.Printf("[Cache] Pre-populated %d symbols into Redis", len(symbols))
		}
	}

	// Load and cache symbol categories
	categories, err := s.DB.GetSymbolCategories()
	if err != nil {
		log.Printf("[Cache] Warning: Failed to load symbol categories from DB: %v", err)
	} else if len(categories) > 0 {
		if err := s.Cache.SetAllSymbolCategories(ctx, categories); err != nil {
			log.Printf("[Cache] Warning: Failed to cache symbol categories: %v", err)
		} else {
			log.Printf("[Cache] Pre-populated %d symbol categories into Redis", len(categories))
		}
	}
}

// @title           Centroid Pricing API
// @version         1.0
// @description     API for market data pricing, symbols, and WebSocket connections.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@centroid.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8002
// @BasePath  /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	// Parse PORT with proper error handling
	portStr := os.Getenv("PORT")
	if portStr == "" {
		portStr = fmt.Sprintf("%d", DefaultPort)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatalf("Invalid PORT value '%s': %v", portStr, err)
	}

	// Initialize components
	fixApp = fix.NewFixApp()
	fiberServer := server.New()
	hub = ws.NewHub(fiberServer.Cache)

	// Pre-populate cache with symbols and categories from database
	prePopulateCache(fiberServer)

	// Start cache refresh scheduler (runs daily at 4:00 AM)
	cacheScheduler = scheduler.NewCacheRefreshScheduler(fiberServer.Cache, fiberServer.DB)
	if err := cacheScheduler.Start(); err != nil {
		log.Printf("[Cache Scheduler] Warning: Failed to start scheduler: %v", err)
	}

	tickPool := worker.NewTickDataWorkerPool(20, 2000000, "./data", fiberServer.DB, fiberServer.Cache)
	defer tickPool.Stop()

	// Start Hub
	go hub.Run()

	// Create subscription handlers
	handlers := &ws.SubscriptionHandlers{
		SubscribeFunc:   fixApp.SubscribeToMarketData,
		UnsubscribeFunc: fixApp.UnsubscribeFromMarketData,
	}

	// Register routes with handlers
	fiberServer.RegisterFiberRoutes(hub, handlers)

	// Set WSHub in fixApp
	fixApp.WSHub = hub
	fixApp.TickWorker = tickPool
	fixApp.Cache = fiberServer.Cache
	fixApp.DB = &fiberServer.DB
	fixApp.Publisher = cache.NewPublisher()

	// Start FIX session
	fixStarted := make(chan error, 1)
	go func() {
		err := fixApp.StartFIX()
		fixStarted <- err
	}()

	// Wait for FIX to start or timeout
	select {
	case err := <-fixStarted:
		if err != nil {
			log.Fatalf("Failed to start FIX session: %v", err)
		}
		log.Println("FIX session started successfully")
	case <-time.After(FixStartTimeout):
		log.Fatalf("FIX session startup timed out after %v", FixStartTimeout)
	}

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	// Start HTTP server
	go func() {
		log.Printf("Starting server on port %d", port)
		err := fiberServer.Listen(fmt.Sprintf(":%d", port))
		if err != nil {
			log.Fatalf("HTTP server error: %s", err)
		}
	}()

	// Run graceful shutdown in a separate goroutine
	go gracefulShutdown(fiberServer, done)

	// Wait for the graceful shutdown to complete
	<-done
	log.Println("Graceful shutdown complete.")
}
