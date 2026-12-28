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
	"strconv"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	for _, text := range []string{"0.004", "47315.66000000", "92233720368.54775807"} {
		raw := []byte(text)
		b.Run(text, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Parse(raw); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(text+"/ParseFloat", func(b *testing.B) {
			for b.Loop() {
				if _, err := strconv.ParseFloat(text, 64); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkNew(b *testing.B) {
	b.Run("no zeros", func(b *testing.B) {
		for b.Loop() {
			_, _ = New(4731566, 2)
		}
	})
	b.Run("6 zeros", func(b *testing.B) {
		for b.Loop() {
			_, _ = New(4731566000000, 8)
		}
	})
}

func BenchmarkCmp(b *testing.B) {
	x, y, z := mustParse(b, "47315.66"), mustParse(b, "47315.67"), mustParse(b, "47315.6")
	b.Run("same places", func(b *testing.B) {
		for b.Loop() {
			x.Cmp(y)
		}
	})
	b.Run("different places", func(b *testing.B) {
		for b.Loop() {
			x.Cmp(z)
		}
	})
}

func BenchmarkFloat64(b *testing.B) {
	x, y := mustParse(b, "47315.66"), mustParse(b, "92233720368.54775807")
	b.Run("short", func(b *testing.B) {
		for b.Loop() {
			x.Float64()
		}
	})
	b.Run("long", func(b *testing.B) {
		for b.Loop() {
			y.Float64()
		}
	})
}

func BenchmarkString(b *testing.B) {
	x := mustParse(b, "47315.66")
	for b.Loop() {
		_ = x.String()
	}
}
