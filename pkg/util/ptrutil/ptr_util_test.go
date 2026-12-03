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

package ptrutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPtr(t *testing.T) {
	t.Parallel()

	{
		v := "s"
		require.Equal(t, &v, Ptr("s"))
	}

	{
		v := 7
		require.Equal(t, &v, Ptr(7))
	}
}

func TestValOrDefault(t *testing.T) {
	t.Parallel()

	val := "val"
	require.Equal(t, val, ValOrDefault(&val, "default"))
	require.Equal(t, "default", ValOrDefault((*string)(nil), "default"))
}

func TestValOrDefaultFunc(t *testing.T) {
	t.Parallel()

	val := "val"
	require.Equal(t, val, ValOrDefaultFunc(&val, func() string { return "default" }))
	require.Equal(t, "default", ValOrDefaultFunc((*string)(nil), func() string { return "default" }))
}
