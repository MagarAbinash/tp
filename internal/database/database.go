package database

import (
	"centroid-pricing/internal/models"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/joho/godotenv/autoload"
)

// Service represents a service that interacts with a database.
type Service interface {
	// Health returns a map of health status information.
	// The keys and values in the map are service-specific.
	Health() map[string]string

	// Close terminates the database connection.
	// It returns an error if the connection cannot be closed.
	Close() error

	// Symbol Cateogry
	GetSymbolCategories() ([]models.SymbolCategory, error)
	GetSymbolCategoryByID(id int) (models.SymbolCategory, error)
	CreateSymbolCategories(category models.SymbolCategory) (models.SymbolCategory, error)
	UpdateSymbolCategories(category models.SymbolCategory) (models.SymbolCategory, error)
	ArchiveSymbolCategories(id int) (models.SymbolCategory, error)

	// Symbols
	GetSymbols() ([]models.Symbol, error)
	GetSymbolByID(id int) (models.Symbol, error)
	GetCategorySymbols(categoryID int) ([]models.Symbol, error)
	AddSymbolParameter(symbol models.SymbolAdmin) (*models.SymbolAdmin, error)
	DeleteSymbolParam(id int) error
	GetAdminSymbols() ([]models.SymbolAdmin, error)
	GetAdminSymbolByID(id int) (models.SymbolAdmin, error)
	GetAdminCategorySymbols(categoryID int) ([]models.SymbolAdmin, error)
	UpdateAdminSymbol(symbol models.SymbolAdmin) (*models.SymbolAdmin, error)
	AddSymbolToCategory(symbol []models.SymbolAdmin) ([]models.SymbolAdmin, error)
	DeleteSymbolFromCategory(symbolIDs []int, categoryID int) error
	InsertSymbols(symbols []models.SymbolSeed) error

	// Minute Bars
	CreateMinuteBars(ctx context.Context, bar models.MinuteBar) (*models.MinuteBar, error)
	GetMinuteBar(ctx context.Context, symbolID int, timestamp time.Time) (*models.MinuteBar, error)
	GetMinuteBars(ctx context.Context, symbolID int, start, end time.Time) ([]*models.MinuteBar, error)
	GetLatestMinuteBars(symbolID int, before time.Time, limit int, tf string) (*models.MinuteBarResponse, error)
	GetLastMinuteBar(ctx context.Context, symbolID int, timeframe string) (*models.MinuteBar, error)
	DeleteOldMinuteBars(ctx context.Context, olderThan time.Time) error
}

type service struct {
	db *sql.DB
}

var (
	dbname     = os.Getenv("PRICING_DB_DATABASE")
	password   = os.Getenv("PRICING_DB_PASSWORD")
	username   = os.Getenv("PRICING_DB_USERNAME")
	port       = os.Getenv("PRICING_DB_PORT")
	host       = os.Getenv("PRICING_DB_HOST")
	dbInstance *service
	once       sync.Once
)

func New() Service {
	once.Do(func() {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true",
			username, password, host, port, dbname)

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			log.Fatal(err)
		}

		// Optimized for a "Pricing" service in a multi-service environment
		db.SetMaxOpenConns(5)                  // Budget: 5 connections
		db.SetMaxIdleConns(5)                  // Keep them warm
		db.SetConnMaxLifetime(3 * time.Minute) // Aggressive 3-min refresh
		db.SetConnMaxIdleTime(2 * time.Minute) // Close truly idle connections

		dbInstance = &service{
			db: db,
		}
	})
	return dbInstance
}

// Health checks the health of the database connection by pinging the database.
// It returns a map with keys indicating various health statistics.
func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	stats := make(map[string]string)

	// Ping the database
	err := s.db.PingContext(ctx)
	if err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("db down: %v", err)
		// log.Fatalf("db down: %v", err) // Log the error and terminate the program
		return stats
	}

	// Database is up, add more statistics
	stats["status"] = "up"
	stats["message"] = "It's healthy"

	// Get database stats (like open connections, in use, idle, etc.)
	dbStats := s.db.Stats()
	stats["open_connections"] = strconv.Itoa(dbStats.OpenConnections)
	stats["in_use"] = strconv.Itoa(dbStats.InUse)
	stats["idle"] = strconv.Itoa(dbStats.Idle)
	stats["wait_count"] = strconv.FormatInt(dbStats.WaitCount, 10)
	stats["wait_duration"] = dbStats.WaitDuration.String()
	stats["max_idle_closed"] = strconv.FormatInt(dbStats.MaxIdleClosed, 10)
	stats["max_lifetime_closed"] = strconv.FormatInt(dbStats.MaxLifetimeClosed, 10)

	// Evaluate stats to provide a health message
	if dbStats.OpenConnections > 40 { // Assuming 50 is the max for this example
		stats["message"] = "The database is experiencing heavy load."
	}
	if dbStats.WaitCount > 1000 {
		stats["message"] = "The database has a high number of wait events, indicating potential bottlenecks."
	}

	if dbStats.MaxIdleClosed > int64(dbStats.OpenConnections)/2 {
		stats["message"] = "Many idle connections are being closed, consider revising the connection pool settings."
	}

	if dbStats.MaxLifetimeClosed > int64(dbStats.OpenConnections)/2 {
		stats["message"] = "Many connections are being closed due to max lifetime, consider increasing max lifetime or revising the connection usage pattern."
	}

	return stats
}

// Close closes the database connection.
// It logs a message indicating the disconnection from the specific database.
// If the connection is successfully closed, it returns nil.
// If an error occurs while closing the connection, it returns the error.
func (s *service) Close() error {
	log.Printf("Disconnected from database: %s", dbname)
	return s.db.Close()
}
