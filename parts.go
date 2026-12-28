// Copyright 2026 Vasiliy Vdovin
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

package dnum

import "math"

// New returns the number mant / 10^places: New(4492510, 2) is 44925.1.
//
// If places is not from 0 to 18, or mant is math.MinInt64, the error is
// ErrRange and the result is 0.
func New(mant int64, places int) (Decimal, error) {
	if places < 0 || places > maxPlaces || mant == math.MinInt64 {
		return Decimal{}, ErrRange
	}
	if mant == 0 {
		return Decimal{}, nil
	}
	for places > 0 && mant%10 == 0 {
		mant /= 10
		places--
	}
	return Decimal{mant, uint8(places)}, nil
}

// Parts returns the mantissa and the number of decimal places of d, from 0 to
// 18: d is mant / 10^places. Zeros at the end are not kept: the parts of
// 44925.10 are 449251 and 1. New of the parts returns d.
func (d Decimal) Parts() (mant int64, places int) {
	return d.mant, int(d.places)
}
