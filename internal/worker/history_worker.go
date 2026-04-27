package worker

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"centroid-pricing/internal/cache"
	db "centroid-pricing/internal/database"
	"centroid-pricing/internal/models"

	"github.com/shopspring/decimal"
)

// TickDataJob is enqueued by ReadPump when new tick data arrives
type TickDataJob models.TickDataEnriched

// TickDataWorkerPool manages 1-minute aggregation
type TickDataWorkerPool struct {
	jobs    chan TickDataJob
	wg      sync.WaitGroup
	quit    chan struct{}
	once    sync.Once
	running bool

	// 1-minute aggregation
	aggMutex    sync.RWMutex
	minuteBars  map[string]*models.MinuteBar // key: "symbolID_YYYY-MM-DD_HH-MM"
	flushTicker *time.Ticker

	// Configuration
	flushInterval time.Duration

	// Database
	db db.Service

	// Cache
	cache cache.Service
}

var tickDataWorker *TickDataWorkerPool

// NewTickDataWorkerPool creates and starts a pool of workers for tick data processing
func NewTickDataWorkerPool(workerCount int, bufferSize int, db db.Service, cache cache.Service) *TickDataWorkerPool {
	tickDataWorker = &TickDataWorkerPool{
		jobs:          make(chan TickDataJob, bufferSize),
		quit:          make(chan struct{}),
		running:       true,
		minuteBars:    make(map[string]*models.MinuteBar),
		flushInterval: time.Minute,
		db:            db,
		cache:         cache,
	}

	for i := 0; i < workerCount; i++ {
		tickDataWorker.wg.Add(1)
		go tickDataWorker.worker()
	}

	tickDataWorker.startMinuteBarFlusher()

	return tickDataWorker
}

// Stop gracefully stops all workers and flushes remaining data
func (t *TickDataWorkerPool) Stop() {
	t.once.Do(func() {
		if !t.running {
			return
		}

		if t.flushTicker != nil {
			t.flushTicker.Stop()
		}

		t.flushMinuteBars()

		close(t.quit)
		close(t.jobs)
		t.wg.Wait()

		t.running = false
	})
}

// Submit enqueues a tick data job
func (t *TickDataWorkerPool) Submit(job TickDataJob) {
	if !t.running {
		log.Printf("TickDataWorkerPool stopped, dropping job for symbol %d", job.ID)
		return
	}

	select {
	case t.jobs <- job:
	default:
		log.Printf("Tick data job queue full — dropping job for symbol %d", job.ID)
	}
}

func (t *TickDataWorkerPool) worker() {
	defer t.wg.Done()
	for {
		select {
		case <-t.quit:
			return
		case job, ok := <-t.jobs:
			if !ok {
				return
			}
			if err := t.processJob(job); err != nil {
				log.Printf("Tick data worker error (symbol %d): %v", job.ID, err)
			}
		}
	}
}

// processJob handles minute bar aggregation
func (t *TickDataWorkerPool) processJob(job TickDataJob) error {
	if err := t.updateMinuteBar(job); err != nil {
		log.Printf("Error updating minute bar for symbol %d: %v", job.ID, err)
	}
	return nil
}


// updateMinuteBar updates the 1-minute aggregation for the tick
func (t *TickDataWorkerPool) updateMinuteBar(job TickDataJob) error {
	minuteTimestamp := job.Timestamp.Truncate(time.Minute)
	key := fmt.Sprintf("%d_%s", job.ID, minuteTimestamp.Format("2006-01-02_15-04"))

	t.aggMutex.Lock()
	defer t.aggMutex.Unlock()

	bar, exists := t.minuteBars[key]
	if !exists {
		bar = &models.MinuteBar{
			SymbolID:    job.ID,
			Timestamp:   minuteTimestamp,
			OpenBid:     job.Bid,
			HighBid:     job.Bid,
			LowBid:      job.Bid,
			CloseBid:    job.Bid,
			OpenAsk:     job.Ask,
			HighAsk:     job.Ask,
			LowAsk:      job.Ask,
			CloseAsk:    job.Ask,
			TickCount:   0,
			Volume:      decimal.Zero,
			LastUpdated: job.Timestamp,
		}
		t.minuteBars[key] = bar
	}

	if job.Bid.Cmp(bar.HighBid) > 0 {
		bar.HighBid = job.Bid
	}
	if job.Bid.Cmp(bar.LowBid) < 0 {
		bar.LowBid = job.Bid
	}
	bar.CloseBid = job.Bid

	if job.Ask.Cmp(bar.HighAsk) > 0 {
		bar.HighAsk = job.Ask
	}
	if job.Ask.Cmp(bar.LowAsk) < 0 {
		bar.LowAsk = job.Ask
	}
	bar.CloseAsk = job.Ask

	bar.TickCount++
	bar.Volume = bar.Volume.Add(
		job.Bid.Add(job.Ask).Div(decimal.NewFromInt(2)),
	)

	bar.LastUpdated = job.Timestamp

	return nil
}

// startMinuteBarFlusher starts the goroutine that flushes minute bars to database
func (t *TickDataWorkerPool) startMinuteBarFlusher() {
	t.flushTicker = time.NewTicker(t.flushInterval)
	t.wg.Add(1)

	go func() {
		defer t.wg.Done()
		for {
			select {
			case <-t.quit:
				return
			case <-t.flushTicker.C:
				t.flushMinuteBars()
			}
		}
	}()
}

// flushMinuteBars saves completed minute bars to database
func (t *TickDataWorkerPool) flushMinuteBars() {
	currentMinute := time.Now().UTC().Truncate(time.Minute)

	t.aggMutex.Lock()
	barsToFlush := make(map[string]*models.MinuteBar)
	for key, bar := range t.minuteBars {
		if bar.Timestamp.Before(currentMinute) {
			barsToFlush[key] = bar
			delete(t.minuteBars, key)
		}
	}
	t.aggMutex.Unlock()

	for key, bar := range barsToFlush {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if _, err := t.db.CreateMinuteBars(ctx, *bar); err != nil {
			log.Printf("Failed to save minute bar %s: %v", key, err)
			t.aggMutex.Lock()
			t.minuteBars[key] = bar
			t.aggMutex.Unlock()
		} else {
			// Successfully saved to DB. Pre-warm the 1m cache and invalidate larger timeframes.
			if t.cache != nil {
				go func(b *models.MinuteBar) {
					bgCtx := context.Background()
					symID := b.SymbolID
					
					// Pre-warm the 1m cache with 24h TTL
					key1m := fmt.Sprintf("minute_bar:%d:1m", symID)
					_ = t.cache.Set(bgCtx, key1m, b, 24*time.Hour)

					// Delete larger timeframes so they re-aggregate from DB on next tick
					_ = t.cache.Delete(bgCtx,
						fmt.Sprintf("minute_bar:%d:5m", symID),
						fmt.Sprintf("minute_bar:%d:15m", symID),
						fmt.Sprintf("minute_bar:%d:30m", symID),
						fmt.Sprintf("minute_bar:%d:1h", symID),
						fmt.Sprintf("minute_bar:%d:4h", symID),
						fmt.Sprintf("minute_bar:%d:1d", symID),
					)
				}(bar)
			}
		}
		cancel()
	}
}


// GetTickDataWorker returns the global tick data worker instance
func GetTickDataWorker() *TickDataWorkerPool {
	return tickDataWorker
}

// GetUnflushedBars returns all minute bars for a symbol that haven't been flushed to DB yet
func (t *TickDataWorkerPool) GetUnflushedBars(symbolID int) []models.MinuteBar {
	if t == nil {
		return nil
	}
	t.aggMutex.RLock()
	defer t.aggMutex.RUnlock()

	var bars []models.MinuteBar
	for _, bar := range t.minuteBars {
		if bar.SymbolID == symbolID {
			bars = append(bars, *bar)
		}
	}

	// Sort by timestamp DESC (newest first) to match DB behavior
	sort.Slice(bars, func(i, j int) bool {
		return bars[i].Timestamp.After(bars[j].Timestamp)
	})

	return bars
}
