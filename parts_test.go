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

import (
	"math"
	"testing"
)

func TestNew(t *testing.T) {
	for _, c := range []struct {
		mant   int64
		places int
		want   Decimal
	}{
		{0, 0, Decimal{}},
		{0, 18, Decimal{}},
		{4492510, 2, Decimal{449251, 1}},
		{100, 2, Decimal{1, 0}},
		{100, 1, Decimal{10, 0}},
		{100, 0, Decimal{100, 0}},
		{-1250, 3, Decimal{-125, 2}},
		{1e18, 18, Decimal{1, 0}},
		{1, 18, Decimal{1, 18}},
		{math.MaxInt64, 18, Decimal{math.MaxInt64, 18}},
		{-math.MaxInt64, 0, Decimal{-math.MaxInt64, 0}},
	} {
		got, err := New(c.mant, c.places)
		if err != nil || got != c.want {
			t.Errorf("New(%d, %d) = %+v, %v; want %+v", c.mant, c.places, got, err, c.want)
		}
	}
}

func TestNewErrors(t *testing.T) {
	for _, c := range []struct {
		mant   int64
		places int
	}{
		{1, -1}, {1, 19}, {0, 19}, {1, 256}, {1, math.MinInt}, {1, math.MaxInt},
		{math.MinInt64, 0}, {math.MinInt64, 18},
	} {
		if got, err := New(c.mant, c.places); err != ErrRange || got != (Decimal{}) {
			t.Errorf("New(%d, %d) = %+v, %v; want 0, ErrRange", c.mant, c.places, got, err)
		}
	}
}

func TestParts(t *testing.T) {
	for _, c := range []struct {
		text   string
		mant   int64
		places int
	}{
		{"0", 0, 0},
		{"44925.10", 449251, 1},
		{"-0.000000000000000001", -1, 18},
		{"1200", 1200, 0},
		{"9223372036854775807", math.MaxInt64, 0},
	} {
		if mant, places := mustParse(t, c.text).Parts(); mant != c.mant || places != c.places {
			t.Errorf("%s: Parts() = %d, %d; want %d, %d", c.text, mant, places, c.mant, c.places)
		}
	}
}
