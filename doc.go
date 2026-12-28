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

// Package dnum is an exact decimal number for the prices and quantities that
// exchanges send as text, built only on the Go standard library.
//
// Model:
//
//   - A Decimal is an int64 mantissa and its own number of decimal places,
//     from 0 to 18: 44925.10 is 449251 with one place. It takes 16 bytes and
//     holds no pointers.
//   - Nothing is ever rounded. A number that does not fit is an error
//     (ErrRange), never a nearby value.
//   - Every value has exactly one representation, so == compares numbers:
//     1.10 == 1.1. A Decimal can be a map key.
//   - The zero value is the number 0.
//   - Parse, New, Parts, Cmp, Sign and Float64 do not allocate memory.
//
// A Decimal is an ordinary value: it is safe to copy and to read from multiple
// goroutines.
package dnum
