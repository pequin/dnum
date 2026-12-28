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

import "errors"

var (
	// ErrSyntax: the text is not a number in the JSON grammar.
	ErrSyntax = errors.New("dnum: invalid number")

	// ErrRange: a Decimal cannot hold the number exactly: it needs more than 18
	// decimal places or a mantissa beyond ±(2⁶³−1).
	ErrRange = errors.New("dnum: number out of range")
)
