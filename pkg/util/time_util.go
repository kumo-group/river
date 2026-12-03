// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package util

import (
	"context"
	"time"
)

// SecondsAsDuration is a simple shortcut for converting seconds represented as
// a float to a `time.Duration`.
func SecondsAsDuration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}

// TickerWithInitialTick is similar to `time.Ticker`, except that it fires once
// immediately upon initialization. It also respects context cancellation and
// prefers to be stopped that way rather than an explicit `Stop` function.
type TickerWithInitialTick struct {
	// C fires once on initial startup, then after each interval has passed.
	C <-chan time.Time

	interval time.Duration
	tickChan chan time.Time
}

// NewTickerWithInitialTick creates a new ticker similar to `time.Ticker`,
// except that it fires once immediately upon initialization. It also respects
// context cancellation and prefers to be stopped that way rather than an
// explicit `Stop` function.
func NewTickerWithInitialTick(ctx context.Context, interval time.Duration) *TickerWithInitialTick {
	// Channel of size one combined with non-blocking send are modeled on how
	// Go's internal ticker works. Ticks may be dropped if the caller falls behind.
	tickChan := make(chan time.Time, 1)

	timer := &TickerWithInitialTick{
		C:        tickChan,
		interval: interval,
		tickChan: tickChan,
	}
	go timer.runLoop(ctx)
	return timer
}

// Sends a non-blocking tick into the ticker's channel. Ticks may be dropped if
// the caller falls behind.
func (t *TickerWithInitialTick) nonBlockingTick(tm time.Time) {
	select {
	case t.tickChan <- tm:
	default:
	}
}

func (t *TickerWithInitialTick) runLoop(ctx context.Context) {
	// Return immediately if context is done.
	select {
	case <-ctx.Done():
		return
	default:
	}

	t.nonBlockingTick(time.Now())

	ticker := time.NewTicker(t.interval)
	for {
		select {
		case <-ctx.Done():
			ticker.Stop()
			return

		case tm := <-ticker.C:
			t.nonBlockingTick(tm)
		}
	}
}
