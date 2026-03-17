package worker

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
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

// TickDataWorkerPool manages CSV writing and 1-minute aggregation
type TickDataWorkerPool struct {
	jobs    chan TickDataJob
	wg      sync.WaitGroup
	quit    chan struct{}
	once    sync.Once
	running bool

	// CSV management (rotates daily)
	csvMutex   sync.Mutex
	csvWriter  *csv.Writer
	csvFile    *os.File
	dataDir    string // directory for CSV files
	currentDay time.Time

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
func NewTickDataWorkerPool(workerCount int, bufferSize int, dataDir string, db db.Service, cache cache.Service) *TickDataWorkerPool {
	// Get absolute path for clarity
	absDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		log.Fatalf("Failed to resolve data directory path: %v", err)
	}
	log.Printf("Tick data will be saved to: %s", absDataDir)

	if err := os.MkdirAll(absDataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory %s: %v", absDataDir, err)
	}

	tickDataWorker = &TickDataWorkerPool{
		jobs:          make(chan TickDataJob, bufferSize),
		quit:          make(chan struct{}),
		running:       true,
		dataDir:       absDataDir,
		minuteBars:    make(map[string]*models.MinuteBar),
		flushInterval: time.Minute,
		db:            db,
		cache:         cache,
	}

	// Open initial daily file
	if err := tickDataWorker.rotateCSVFile(time.Now().UTC()); err != nil {
		log.Fatalf("Failed to initialize CSV file: %v", err)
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

		t.closeCSVFile()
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

// processJob handles CSV writing and minute bar aggregation
func (t *TickDataWorkerPool) processJob(job TickDataJob) error {
	if err := t.writeToCSV(job); err != nil {
		log.Printf("Error writing to CSV for symbol %d: %v", job.ID, err)
	}
	if err := t.updateMinuteBar(job); err != nil {
		log.Printf("Error updating minute bar for symbol %d: %v", job.ID, err)
	}
	return nil
}

// rotateCSVFile closes old file and opens a new one for the given day
func (t *TickDataWorkerPool) rotateCSVFile(ts time.Time) error {
	day := ts.UTC().Truncate(24 * time.Hour)
	if !day.After(t.currentDay) && t.csvFile != nil {
		// Already using today's file
		return nil
	}

	// Close old file
	t.closeCSVFile()

	// Create new file
	fileName := fmt.Sprintf("tickdata_%s.csv", day.Format("2006-01-02"))
	filePath := filepath.Join(t.dataDir, fileName)

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open CSV file %s: %w", filePath, err)
	}

	writer := csv.NewWriter(file)

	// Write headers if file is new
	stat, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat CSV file: %w", err)
	}
	if stat.Size() == 0 {
		headers := []string{"ID", "SymbolID", "Bid", "Ask", "High", "Low", "Spread", "Timestamp"}
		if err := writer.Write(headers); err != nil {
			return fmt.Errorf("failed to write CSV headers: %w", err)
		}
		writer.Flush()
	}

	t.csvFile = file
	t.csvWriter = writer
	t.currentDay = day

	log.Printf("Rotated CSV file: %s", filePath)
	return nil
}

// writeToCSV writes tick data to the correct daily CSV file
func (t *TickDataWorkerPool) writeToCSV(job TickDataJob) error {
	t.csvMutex.Lock()
	defer t.csvMutex.Unlock()

	// Rotate file if day changed
	if err := t.rotateCSVFile(job.Timestamp); err != nil {
		return err
	}

	record := []string{
		fmt.Sprintf("%d", job.ID),
		fmt.Sprintf("%s", job.Bar.Open.StringFixed(8)),
		fmt.Sprintf("%s", job.Bar.High.StringFixed(8)),
		fmt.Sprintf("%s", job.Bar.Low.StringFixed(8)),
		fmt.Sprintf("%s", job.Bar.Close.StringFixed(8)),
		fmt.Sprintf("%d", job.Bar.Volume),
		job.Timestamp.Format(time.RFC3339),
	}

	if err := t.csvWriter.Write(record); err != nil {
		return err
	}
	t.csvWriter.Flush()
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for key, bar := range barsToFlush {
		if _, err := t.db.CreateMinuteBars(ctx, *bar); err != nil {
			log.Printf("Failed to save minute bar %s: %v", key, err)
			t.aggMutex.Lock()
			t.minuteBars[key] = bar
			t.aggMutex.Unlock()
		}
	}
}

// closeCSVFile closes the current CSV file
func (t *TickDataWorkerPool) closeCSVFile() {
	if t.csvWriter != nil {
		t.csvWriter.Flush()
	}
	if t.csvFile != nil {
		t.csvFile.Close()
	}
	t.csvWriter = nil
	t.csvFile = nil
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
