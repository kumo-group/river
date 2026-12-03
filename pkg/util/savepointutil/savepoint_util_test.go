// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package savepointutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBeginOnlyOnce(t *testing.T) {
	t.Parallel()

	beginOnce := NewBeginOnlyOnce(nil)

	require.NoError(t, beginOnce.Begin())
	require.False(t, beginOnce.IsDone())

	// Trying to begin again is an error because there's already a
	// subtransaction in progress.
	require.EqualError(t, beginOnce.Begin(), "subtransaction already in progress")

	childBeginOnce := NewBeginOnlyOnce(beginOnce)

	childBeginOnce.Done()
	require.False(t, beginOnce.IsDone())
	require.True(t, childBeginOnce.IsDone())

	// Now that a subtransaction has been finished, Begin can be called again.
	require.NoError(t, beginOnce.Begin())
}
