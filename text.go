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

import "encoding"

var (
	_ encoding.TextAppender    = Decimal{}
	_ encoding.TextMarshaler   = Decimal{}
	_ encoding.TextUnmarshaler = (*Decimal)(nil)
)

// AppendText appends the text of d, the same as String, to b. The error is
// always nil. It allocates only if b has no room.
func (d Decimal) AppendText(b []byte) ([]byte, error) {
	return d.append(b), nil
}

// MarshalText returns the text of d, the same as String. The error is always
// nil.
//
// encoding/json writes a Decimal through it, as a JSON string: "44925.1". A
// JSON number would lose digits in every reader that keeps numbers in float64.
func (d Decimal) MarshalText() ([]byte, error) {
	return d.append(nil), nil
}

// UnmarshalText sets d to the number in text, as Parse reads it. With an error,
// ErrSyntax or ErrRange, d does not change.
//
// encoding/json reads a Decimal through it, from a JSON string only: a JSON
// number without quotes is an error. null does not reach UnmarshalText:
// encoding/json leaves d unchanged, encoding/json/v2 sets it to 0.
func (d *Decimal) UnmarshalText(text []byte) error {
	parsed, err := Parse(text)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
