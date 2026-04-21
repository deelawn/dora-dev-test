package consumer

import (
	"context"
	"dora-dev-test/data"
	"dora-dev-test/datastore"
	"log"
	"sync"
)

const maxPoolWorkers = 3

type Consumer interface {
	Start(ctx context.Context, tickCh <-chan data.Tick)
	Save(ctx context.Context, tick data.Tick) error
}

type consumer struct {
	ds          datastore.DataStore
	poolManager sync.RWMutex
	workers     map[string]chan struct{}
}

func (c *consumer) getResource(id string) {
	c.poolManager.Lock()
	_, ok := c.workerPools[id]
	if !ok {
		c.workerPools[id] = make(chan struct{}, maxPoolWorkers)
	}
	c.poolManager.Unlock()
	<-c.workerPools[id]
}

type worker struct {
	l            log.Logger
	ticksCh      chan data.Tick
	ctx          context.Context
	resourcePool chan struct{}
	// failStore / DLQ interface
}

func (w *worker) Start() {
	w.resourcePool = make(chan struct{}, maxPoolWorkers)
	for {
		select {
		case <-w.ctx.Done():
			return
		case tick := <-w.ticksCh:
			<-w.resourcePool
			defer func() { w.resourcePool <- struct{}{} }()
			if err := w.Save(tick); err != nil {
				// w.l.
				// log here
				// retry
				// write to DLQ ON TERMINAL FAILURE
			}
		}
	}
}

func (c *consumer) Start(ctx context.Context, tickCh <-chan data.Tick) {
	for {
		select {
		case <-ctx.Done():
			return
		case tick := <-tickCh:
			go func() {
				c.getResource(tick.AssetID)
				c.Save(ctx, tick)
				c.workerPools[tick.AssetID] <- struct{}{}
			}()

			// Add additional cases if necessary
			// TODO: New candles should be saved on the minute every minute
		}
	}
}

func (w *worker) Save(tick data.Tick) error {
	// TODO: Implement the logic to save the tick data to the datastore
	return nil
}

func NewConsumer(ds datastore.DataStore) Consumer {
	c := &consumer{
		ds: ds,
	}

	c.workers = map[string]chan struct{}{}
	return c
}
