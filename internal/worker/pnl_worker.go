package worker

import (
	"log"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

var (
	pnlWorker                     *PnLWorkerPool
	CalculateUnrealizedProfitLoss func(symbolID int, currentBidPrice, currentAskPrice decimal.Decimal, stampTime time.Time) error
)

// PnLJob is enqueued by ReadPump when new tick data arrives
type PnLJob struct {
	SymbolID        int
	CurrentBidPrice decimal.Decimal
	CurrentAskPrice decimal.Decimal
	Timestamp       time.Time
}

// PnLWorkerPool manages a fixed number of workers and a bounded job queue
type PnLWorkerPool struct {
	jobs    chan PnLJob
	wg      sync.WaitGroup
	quit    chan struct{}
	once    sync.Once
	running bool
}

// NewPnLWorkerPool creates and starts a pool of workers.
// workerCount should match DB concurrency capacity,
// bufferSize should be >= expected bursts of tick updates.
func NewPnLWorkerPool(workerCount int, bufferSize int) *PnLWorkerPool {
	pnlWorker = &PnLWorkerPool{
		jobs:    make(chan PnLJob, bufferSize),
		quit:    make(chan struct{}),
		running: true,
	}
	for i := 0; i < workerCount; i++ {
		pnlWorker.wg.Add(1)
		go pnlWorker.worker()
	}
	return pnlWorker
}

// Stop gracefully stops all workers and drains jobs
func (p *PnLWorkerPool) Stop() {
	p.once.Do(func() {
		if !p.running {
			return
		}
		close(p.quit)
		close(p.jobs)
		p.wg.Wait()
		p.running = false
	})
}

// Submit enqueues a job; if queue is full, it drops the job with a warning.
func (p *PnLWorkerPool) Submit(job PnLJob) {
	if !p.running {
		log.Printf("PnLWorkerPool stopped, dropping job for symbol %d", job.SymbolID)
		return
	}
	select {
	case p.jobs <- job:
	default:
		// Queue full — drop or later replace with backpressure strategy
		log.Printf("PnL job queue full — dropping job for symbol %d", job.SymbolID)
	}
}

func (p *PnLWorkerPool) worker() {
	defer p.wg.Done()
	for {
		select {
		case <-p.quit:
			return
		case job, ok := <-p.jobs:
			if !ok {
				return
			}
			if err := p.processJob(job); err != nil {
				log.Printf("PnL worker error (symbol %d): %v", job.SymbolID, err)
			}
		}
	}
}

// processJob calls database service to calculate & update unrealized PnL
func (p *PnLWorkerPool) processJob(job PnLJob) error {
	if err := CalculateUnrealizedProfitLoss(job.SymbolID, job.CurrentBidPrice, job.CurrentAskPrice, job.Timestamp); err != nil {
		log.Printf("Error calculating PnL for symbol %d: %v", job.SymbolID, err)
	}

	return nil
}
