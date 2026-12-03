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

package util_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kumo-group/river/pkg/util"
	"github.com/stretchr/testify/require"
)

func TestSecondsAsDuration(t *testing.T) {
	t.Parallel()

	require.Equal(t, 1*time.Second, util.SecondsAsDuration(1.0))
}

func TestTickerWithInitialTick(t *testing.T) {
	t.Parallel()

	t.Run("TicksImmediately", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			now := time.Now()
			ticker := util.NewTickerWithInitialTick(ctx, time.Hour)
			synctest.Wait()
			select {
			case tick := <-ticker.C:
				require.Equal(t, now, tick)
			default:
				t.Fatal("Initial tick was not immediate")
			}
		})
	})

	t.Run("TicksPeriodically", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			const interval = 100 * time.Microsecond
			now := time.Now()
			ticker := util.NewTickerWithInitialTick(ctx, interval)
			synctest.Wait()
			require.Equal(t, now, <-ticker.C)

			for range 9 {
				time.Sleep(interval - time.Nanosecond)
				synctest.Wait()
				require.Empty(t, ticker.C)
				time.Sleep(time.Nanosecond)
				synctest.Wait()
				now = now.Add(interval)
				select {
				case tick := <-ticker.C:
					require.Equal(t, now, tick)
				default:
					t.Fatal("Periodic tick was not delivered")
				}
			}
		})
	})
}
