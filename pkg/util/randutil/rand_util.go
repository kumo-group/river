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

package randutil

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"math/rand/v2"
	"time"
)

// DurationBetween generates a random duration in the range of [lowerLimit, upperLimit).
func DurationBetween(lowerLimit, upperLimit time.Duration) time.Duration {
	return time.Duration(IntBetween(int(lowerLimit), int(upperLimit)))
}

func Hex(length int) string {
	bytes := make([]byte, length)
	if _, err := cryptorand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}

// IntBetween generates a random number in the range of [lowerLimit, upperLimit).
func IntBetween(lowerLimit, upperLimit int) int {
	return rand.IntN(upperLimit-lowerLimit) + lowerLimit
}
