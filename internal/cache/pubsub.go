package cache

import (
	"centroid-pricing/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

const (
	// TickDataChannel is the base channel name for tick data
	TickDataChannel = "tickdata"
)

// Publisher provides methods to publish tick data to Redis Pub/Sub channels
type Publisher interface {
	// PublishTickData publishes tick data to a symbol-specific channel
	PublishTickData(ctx context.Context, symbol string, tickData models.TickDataEnriched) error

	// PublishTickDataToChannel publishes tick data to a specific channel
	PublishTickDataToChannel(ctx context.Context, channel string, tickData models.TickDataEnriched) error

	// Close closes the publisher connection
	Close() error
}

type publisher struct {
	client *redis.Client
}

var publisherInstance *publisher

// NewPublisher creates a new Publisher instance using the existing Redis connection
func NewPublisher() Publisher {
	if publisherInstance != nil {
		return publisherInstance
	}

	// Reuse the Redis client from the cache service
	svc := New()
	if svc == nil {
		log.Println("[Publisher] Failed to get Redis service")
		return nil
	}

	// Get the underlying client
	cacheSvc, ok := svc.(*service)
	if !ok {
		log.Println("[Publisher] Failed to cast service to *service")
		return nil
	}

	publisherInstance = &publisher{
		client: cacheSvc.client,
	}

	log.Println("[Publisher] Redis publisher initialized")
	return publisherInstance
}

// NewPublisherWithClient creates a new Publisher with a custom Redis client
func NewPublisherWithClient(client *redis.Client) Publisher {
	return &publisher{
		client: client,
	}
}

// PublishTickData publishes tick data to a symbol-specific channel
// Channel format: tickdata:<symbol_id> (e.g., tickdata:1, tickdata:2)
func (p *publisher) PublishTickData(ctx context.Context, symbol string, tickData models.TickDataEnriched) error {
	// Use symbol ID if available, otherwise use symbol name
	var channel string
	if tickData.SymbolID > 0 {
		channel = fmt.Sprintf("%s:%d", TickDataChannel, tickData.SymbolID)
	} else {
		channel = fmt.Sprintf("%s:%s", TickDataChannel, symbol)
	}

	return p.PublishTickDataToChannel(ctx, channel, tickData)
}

// PublishTickDataToChannel publishes tick data to a specific channel
func (p *publisher) PublishTickDataToChannel(ctx context.Context, channel string, tickData models.TickDataEnriched) error {
	data, err := json.Marshal(tickData)
	if err != nil {
		return fmt.Errorf("failed to marshal tick data: %w", err)
	}

	result := p.client.Publish(ctx, channel, data)
	if err := result.Err(); err != nil {
		return fmt.Errorf("failed to publish to channel %s: %w", channel, err)
	}

	// Log the number of subscribers that received the message
	subscribers := result.Val()
	if subscribers > 0 {
		log.Printf("[Publisher] Published tick data to %s (%d subscribers)", channel, subscribers)
	}

	return nil
}

// Close closes the publisher (currently no-op since we share the Redis client)
func (p *publisher) Close() error {
	// We don't close the client here since it's shared with the cache service
	log.Println("[Publisher] Publisher closed")
	return nil
}
