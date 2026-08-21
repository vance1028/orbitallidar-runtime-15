package service

import (
	"context"
	"time"

	"orbital-lidar-control/internal/rangingfeed"
)

type RangingFeedControl struct {
	manager  *rangingfeed.Manager
	capacity *rangingfeed.Capacity
	lease    rangingfeed.FenceLease
	bus      *rangingfeed.Broadcaster
}

func NewRangingFeedControl(manager *rangingfeed.Manager) *RangingFeedControl {
	if manager == nil {
		manager = rangingfeed.NewManager()
	}
	return &RangingFeedControl{manager: manager, capacity: rangingfeed.NewCapacity(), bus: rangingfeed.NewBroadcaster()}
}

func (c *RangingFeedControl) Open(scope rangingfeed.Scope, expected int, labels map[string]string) (rangingfeed.Stream, error) {
	return c.manager.Open(scope, expected, labels)
}

func (c *RangingFeedControl) Append(ctx context.Context, key string, index int, digest string, payload []byte) (bool, error) {
	return c.manager.Append(ctx, key, index, digest, payload)
}

func (c *RangingFeedControl) Snapshot(key string) (rangingfeed.Stream, bool) {
	return c.manager.Snapshot(key)
}

func (c *RangingFeedControl) Finalize(ctx context.Context, key string, version int64, checksum string, audit func(rangingfeed.Record) error) (rangingfeed.Record, error) {
	return c.manager.Finalize(ctx, key, version, checksum, audit)
}

func (c *RangingFeedControl) AwaitComplete(ctx context.Context, key string) error {
	return c.manager.AwaitComplete(ctx, key)
}

func (c *RangingFeedControl) Decode(ctx context.Context, timeout time.Duration, decoder rangingfeed.Decoder, codec string, payload []byte) ([]byte, error) {
	decodeCtx, cancel := rangingfeed.DerivedContext(ctx, timeout)
	defer cancel()
	if err := decodeCtx.Err(); err != nil {
		return nil, err
	}
	return rangingfeed.Decode(decoder, codec, payload)
}

func (c *RangingFeedControl) ReserveChannel(scope string, limit int) error {
	return c.capacity.Reserve(scope, limit)
}

func (c *RangingFeedControl) ChannelUsage(scope string) int { return c.capacity.Used(scope) }

func (c *RangingFeedControl) AcquireWorker(owner string, now time.Time, ttl time.Duration) (uint64, bool) {
	return c.lease.Acquire(owner, now, ttl)
}

func (c *RangingFeedControl) CommitWorker(owner string, token uint64, now time.Time) bool {
	return c.lease.Commit(owner, token, now)
}

func (c *RangingFeedControl) WaitRetry(ctx context.Context, delay time.Duration) error {
	return rangingfeed.WaitRetry(ctx, delay)
}

func (c *RangingFeedControl) WrapAndClassify(operation string, err error) (int, string) {
	return rangingfeed.Classify(rangingfeed.Wrap(operation, err))
}

func (c *RangingFeedControl) RunLimited(ctx context.Context, limiter *rangingfeed.Limiter, operation func() error) error {
	return limiter.Run(ctx, operation)
}

func (c *RangingFeedControl) DecodeBatch(ctx context.Context, tracker *rangingfeed.ResourceTracker, inputs [][]byte, decode func([]byte) error) error {
	return rangingfeed.DecodeBatch(ctx, tracker, inputs, decode)
}

func (c *RangingFeedControl) Subscribe(buffer int) (<-chan []byte, func()) {
	channel, _ := c.bus.Subscribe(buffer)
	return channel, c.bus.CancelAll
}

func (c *RangingFeedControl) Publish(payload []byte) { c.bus.Publish(payload) }

func (c *RangingFeedControl) Deliver(ctx context.Context, sink rangingfeed.Sink, payload []byte, attempts int, wait time.Duration) error {
	return rangingfeed.Deliver(ctx, sink, payload, attempts, wait)
}

func (c *RangingFeedControl) RunWorker(ctx context.Context, source <-chan []byte, handle func([]byte) error) error {
	return rangingfeed.RunWorker(ctx, source, handle)
}
