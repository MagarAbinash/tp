package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// Service represents a service that interacts with Redis cache.
type Service interface {
	// Health returns a map of health status information.
	Health() map[string]string

	// Close terminates the Redis connection.
	Close() error

	// CRUD Operations
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	GetJSON(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, keys ...string) (int64, error)

	// Additional utility methods
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Expire(ctx context.Context, key string, expiration time.Duration) error
	TTL(ctx context.Context, key string) (time.Duration, error)

	// Symbol cache operations
	SetSymbol(ctx context.Context, symbol models.Symbol) error
	SetAllSymbols(ctx context.Context, symbols []models.Symbol) error
	GetSymbolByName(ctx context.Context, name string) *models.Symbol
	GetSymbolByID(ctx context.Context, id int) *models.Symbol
	GetSymbolsByCategoryID(ctx context.Context, categoryID int) []models.Symbol
	SetSymbolsByCategory(ctx context.Context, categoryID int, symbols []models.Symbol) error
	GetAllSymbols(ctx context.Context) []models.Symbol
	DeleteSymbol(ctx context.Context, name string, id int) error
	RefreshSymbols(ctx context.Context, symbols []models.Symbol) error

	// Symbol category cache operations
	SetSymbolCategory(ctx context.Context, category models.SymbolCategory) error
	SetAllSymbolCategories(ctx context.Context, categories []models.SymbolCategory) error
	GetSymbolCategoryByID(ctx context.Context, id int) *models.SymbolCategory
	GetAllSymbolCategories(ctx context.Context) []models.SymbolCategory
	RemoveSymbolCategory(ctx context.Context, id int) error
	RefreshSymbolCategories(ctx context.Context, categories []models.SymbolCategory) error

	// Account Group Parameters cache operations (startup)
	GetAccountGroupSymbolCategoryParam(ctx context.Context, groupID, categoryID int) *models.AccountGroupSymbolCategoryParam
	GetSymbolGroupParam(ctx context.Context, groupID, symbolID int) *models.AccountGroupSymbolParam

	// Account cache operations (login/logout)
	GetAccount(ctx context.Context, accountID int) *models.Account
	GetAccountParameter(ctx context.Context, accountID int) *models.AccountParameter
	GetAccountSymbolParameter(ctx context.Context, accountID, symbolID int) *models.AccountSymbolParameter
	GetAccountSymbolParameters(ctx context.Context, accountID int) []models.AccountSymbolParameter
	GetAccountSymbolGroup(ctx context.Context, groupID int) []models.SymbolGroup

	// Resolved parameters cache operations
	GetResolvedParams(ctx context.Context, accountID, symbolID int) *models.ResolvedAccountParams

	// Symbol price cache operations (for dummy trading)
	SetCurrentPrice(ctx context.Context, price *models.CurrentPrice) error
	SetCurrentPriceFromTick(ctx context.Context, tick *models.TickDataEnriched) error
	GetCurrentPriceByID(ctx context.Context, symbolID int) *models.CurrentPrice
	GetCurrentPriceByName(ctx context.Context, symbol string) *models.CurrentPrice
	GetBidByID(ctx context.Context, symbolID int) decimal.Decimal
	GetAskByID(ctx context.Context, symbolID int) decimal.Decimal
	GetBidByName(ctx context.Context, symbol string) decimal.Decimal
	GetAskByName(ctx context.Context, symbol string) decimal.Decimal
	DeletePrice(ctx context.Context, symbolID int, symbol string) error
}

type service struct {
	client *redis.Client
}

var (
	redisHost = os.Getenv("REDIS_HOST")
	redisPort = os.Getenv("REDIS_PORT")
	// redisUser     = os.Getenv("REDIS_USER")
	redisPassword = os.Getenv("REDIS_PASSWORD")
	redisInstance *service
)

func New() Service {
	// Reuse Connection
	if redisInstance != nil {
		return redisInstance
	}

	// Default port if not set
	if redisPort == "" {
		redisPort = "6379"
	}

	// Default host if not set
	if redisHost == "" {
		redisHost = "redis"
	}

	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
		Password: redisPassword,
		DB:       0, // default DB
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	}

	redisInstance = &service{
		client: client,
	}
	return redisInstance
}

// Health checks the health of the Redis connection by pinging Redis.
func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	stats := make(map[string]string)

	// Ping Redis
	err := s.client.Ping(ctx).Err()
	if err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("redis down: %v", err)
		return stats
	}

	// Redis is up
	stats["status"] = "up"
	stats["message"] = "Redis is healthy"

	// Get Redis info
	info, err := s.client.Info(ctx, "clients", "memory").Result()
	if err == nil {
		stats["info"] = info
	}

	// Get pool stats
	poolStats := s.client.PoolStats()
	stats["total_conns"] = fmt.Sprintf("%d", poolStats.TotalConns)
	stats["idle_conns"] = fmt.Sprintf("%d", poolStats.IdleConns)

	return stats
}

// Close closes the Redis connection.
func (s *service) Close() error {
	log.Println("Disconnected from Redis")
	return s.client.Close()
}

// ============================================
// CRUD Operations
// ============================================

// Set stores a key-value pair with optional expiration.
// Value can be any type - it will be JSON encoded if not a string/[]byte.
func (s *service) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	var data interface{}

	switch v := value.(type) {
	case string, []byte:
		data = v
	default:
		// JSON encode complex types
		jsonData, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		data = jsonData
	}

	return s.client.Set(ctx, key, data, expiration).Err()
}

// Get retrieves a value by key.
func (s *service) Get(ctx context.Context, key string) (string, error) {
	result, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("key %s not found", key)
	}
	return result, err
}

// GetJSON retrieves a value by key and unmarshals it into the destination.
func (s *service) GetJSON(ctx context.Context, key string, dest interface{}) error {
	result, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("key %s not found", key)
	}
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(result), dest)
}

// Delete removes one or more keys.
func (s *service) Delete(ctx context.Context, keys ...string) error {
	return s.client.Del(ctx, keys...).Err()
}

// Exists checks if keys exist. Returns the count of existing keys.
func (s *service) Exists(ctx context.Context, keys ...string) (int64, error) {
	return s.client.Exists(ctx, keys...).Result()
}

// ============================================
// Utility Operations
// ============================================

// SetNX sets a key only if it doesn't exist (useful for locks).
func (s *service) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	var data interface{}

	switch v := value.(type) {
	case string, []byte:
		data = v
	default:
		jsonData, err := json.Marshal(v)
		if err != nil {
			return false, fmt.Errorf("failed to marshal value: %w", err)
		}
		data = jsonData
	}

	return s.client.SetNX(ctx, key, data, expiration).Result()
}

// Expire sets a timeout on a key.
func (s *service) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return s.client.Expire(ctx, key, expiration).Err()
}

// TTL returns the remaining time to live of a key.
func (s *service) TTL(ctx context.Context, key string) (time.Duration, error) {
	return s.client.TTL(ctx, key).Result()
}

// Client returns the underlying Redis client for advanced operations.
func (s *service) Client() *redis.Client {
	return s.client
}
