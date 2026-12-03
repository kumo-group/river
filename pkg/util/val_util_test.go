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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValOrDefault(t *testing.T) {
	t.Parallel()

	require.Equal(t, 1, ValOrDefault(0, 1))
	require.Equal(t, 5, ValOrDefault(5, 1))

	require.Equal(t, "default", ValOrDefault("", "default"))
	require.Equal(t, "hello", ValOrDefault("hello", "default"))
}

func TestValOrDefaultFunc(t *testing.T) {
	t.Parallel()

	require.Equal(t, 1, ValOrDefaultFunc(0, func() int { return 1 }))
	require.Equal(t, 5, ValOrDefaultFunc(5, func() int { return 1 }))

	require.Equal(t, "default", ValOrDefaultFunc("", func() string { return "default" }))
	require.Equal(t, "hello", ValOrDefaultFunc("hello", func() string { return "default" }))
}
