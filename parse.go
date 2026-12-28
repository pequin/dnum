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
	"math/bits"
)

// maxExponent is where the exponent of the text stops growing. It is beyond
// any count of digits a text can have, so a saturated exponent cannot be
// brought back into range by the digits.
const maxExponent = 1 << 60

// Parse reads a number written in the JSON grammar: -12, 0.00001200, 1e-05.
// The whole text must be the number: an empty text, spaces, quotes, a leading
// "+" or a leading zero as in 007 are ErrSyntax.
//
// The result is exact. If a Decimal cannot hold the number, the error is
// ErrRange. Zeros at the end do not count: 1.000000000000000000000 is 1.
//
// With an error the result is 0. Parse does not keep text.
func Parse[T ~string | ~[]byte](text T) (Decimal, error) {
	var (
		mant  uint64 // the digits so far, without the zeros at the end
		zeros int64  // how many zeros at the end are not in mant
		frac  int64  // how many digits stand after the point
		over  bool   // mant does not fit; the syntax is still to be checked
	)

	i := 0
	negative := len(text) > 0 && text[0] == '-'
	if negative {
		i++
	}

	first := i
	point := -1
digits:
	for ; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '0':
			zeros++
		case '1' <= c && c <= '9':
			if mant == 0 {
				mant, zeros = uint64(c-'0'), 0
				continue
			}
			if zeros >= maxPlaces {
				over = true
				continue
			}
			hi, lo := bits.Mul64(mant, pow10[zeros+1])
			digit := uint64(c - '0')
			if hi != 0 || lo > math.MaxInt64-digit {
				over = true
				continue
			}
			mant, zeros = lo+digit, 0
		case c == '.' && point < 0:
			point = i
		default:
			break digits
		}
	}

	whole := i - first
	if point >= 0 {
		whole = point - first
		frac = int64(i - point - 1)
		if frac == 0 {
			return Decimal{}, ErrSyntax
		}
	}
	if whole == 0 || whole > 1 && text[first] == '0' {
		return Decimal{}, ErrSyntax
	}

	var exponent int64
	if i < len(text) {
		if text[i] != 'e' && text[i] != 'E' {
			return Decimal{}, ErrSyntax
		}
		i++
		minus := false
		if i < len(text) && (text[i] == '+' || text[i] == '-') {
			minus = text[i] == '-'
			i++
		}
		if i == len(text) {
			return Decimal{}, ErrSyntax
		}
		for ; i < len(text); i++ {
			c := text[i]
			if c < '0' || c > '9' {
				return Decimal{}, ErrSyntax
			}
			if exponent < maxExponent/10 {
				exponent = exponent*10 + int64(c-'0')
			} else {
				exponent = maxExponent
			}
		}
		if minus {
			exponent = -exponent
		}
	}

	if over {
		return Decimal{}, ErrRange
	}
	if mant == 0 {
		return Decimal{}, nil
	}

	// The number is mant × 10^exponent, and mant does not end with a zero.
	exponent += zeros - frac
	var places uint8
	switch {
	case exponent < -maxPlaces || exponent > maxPlaces:
		return Decimal{}, ErrRange
	case exponent < 0:
		places = uint8(-exponent)
	case exponent > 0:
		hi, lo := bits.Mul64(mant, pow10[exponent])
		if hi != 0 || lo > math.MaxInt64 {
			return Decimal{}, ErrRange
		}
		mant = lo
	}
	if negative {
		return Decimal{-int64(mant), places}, nil
	}
	return Decimal{int64(mant), places}, nil
}
