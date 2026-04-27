package main

import (
	"centroid-pricing/internal/cache"
	"centroid-pricing/internal/dummy"
	"centroid-pricing/internal/fix"
	"centroid-pricing/internal/params"
	"centroid-pricing/internal/scheduler"
	"centroid-pricing/internal/server"
	"centroid-pricing/internal/service"
	utils "centroid-pricing/internal/utility"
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
	fixApp           *fix.PricingApplication
	dummyServer      *dummy.DummyServer
	hub              *ws.Hub
	cacheScheduler   *scheduler.CacheRefreshScheduler
	cleanupScheduler *scheduler.MinuteBarCleanupScheduler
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

	// Stop schedulers
	if cacheScheduler != nil {
		cacheScheduler.Stop()
	}
	if cleanupScheduler != nil {
		cleanupScheduler.Stop()
	}

	// Stop FIX session or dummy server
	if dummyServer != nil {
		dummyServer.Stop()
	}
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

// @title           Centroid Pricing API
// @version         1.0
// @description     API for market data pricing, symbols, and WebSocket connections.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@centroid.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath  /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @Security Bearer
func main() {
	// Initialize file logger for error logging
	if err := utils.InitLogger("./tmp/server", "log.output"); err != nil {
		log.Printf("Warning: Failed to initialize file logger: %v", err)
	}
	defer utils.CloseLogger()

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

	// Create params resolver with cache-first, API-fallback logic
	paramsClient := params.NewClient()
	paramsResolver := params.NewResolver(fiberServer.Cache, paramsClient)
	hub = ws.NewHub(fiberServer.Cache, paramsResolver)

	// Check if dummy server mode is enabled (must check early to skip DB-write operations)
	useDummyServer := os.Getenv("USE_DUMMY_SERVER") == "true"

	// Pre-populate cache with symbols and categories from database (read-only, needed for both modes)
	service.PrePopulateCache(fiberServer.DB, fiberServer.Cache)

	if useDummyServer {
		// Dummy mode: Skip database write operations
		log.Println("[DummyMode] Running in dummy server mode - database write operations disabled")
		// Note: ws.GetLastMinuteBar will be set after dummy server is created
	} else {
		// Normal mode: Set up database-dependent operations
		mbCache := cache.NewMinuteBarCache(fiberServer.Cache, fiberServer.DB.GetLastMinuteBar, 24*time.Hour)
		ws.GetLastMinuteBar = mbCache.GetLastMinuteBar

		// Start cache refresh scheduler (runs daily at 4:00 AM)
		cacheScheduler = scheduler.NewCacheRefreshScheduler(fiberServer.Cache, fiberServer.DB)
		if err := cacheScheduler.Start(); err != nil {
			log.Printf("[Cache Scheduler] Warning: Failed to start scheduler: %v", err)
		}

		// Start minute bar cleanup scheduler (runs daily at 4:00 AM)
		cleanupScheduler = scheduler.NewMinuteBarCleanupScheduler(fiberServer.DB)
		if err := cleanupScheduler.Start(); err != nil {
			log.Printf("[Cleanup Scheduler] Warning: Failed to start scheduler: %v", err)
		}
	}

	// Start Hub
	go hub.Run()

	// Register routes with handlers
	fiberServer.RegisterFiberRoutes(hub)

	if useDummyServer {
		// Start dummy server for simulated market data (no DB writes)
		log.Println("Starting dummy server for simulated market data...")
		dummyServer = dummy.NewDummyServer(hub, fiberServer.Cache, fiberServer.DB)
		dummyServer.Start(context.Background())

		// Set up bar generator for chart data (must be AFTER server creation)
		mbCache := cache.NewMinuteBarCache(fiberServer.Cache, dummyServer.BarGenerator.GetLastMinuteBar, 24*time.Hour)
		ws.GetLastMinuteBar = mbCache.GetLastMinuteBar

		log.Println("Dummy server started successfully - prices cached to Redis only")
	} else {
		// Set up FIX with tick worker (writes to DB)
		tickPool := worker.NewTickDataWorkerPool(20, 2000000, fiberServer.DB, fiberServer.Cache)
		defer tickPool.Stop()

		// Set WSHub in fixApp
		fixApp.WSHub = hub
		fixApp.TickWorker = tickPool
		fixApp.Cache = fiberServer.Cache
		fixApp.DB = &fiberServer.DB
		fixApp.Publisher = cache.NewPublisher()

		// Start FIX session for real market data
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
			// Note: Symbol subscriptions are now handled automatically in OnLogon callback
		case <-time.After(FixStartTimeout):
			log.Fatalf("FIX session startup timed out after %v", FixStartTimeout)
		}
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
