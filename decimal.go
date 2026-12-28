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
	"cmp"
	"math/bits"
	"slices"
	"strconv"
)

// maxPlaces is the largest number of decimal places: 10^18 is the largest
// power of ten in an int64.
const maxPlaces = 18

// maxFloatInt is 2^53: every integer up to it is a float64 exactly.
const maxFloatInt = 1 << 53

var pow10 = [maxPlaces + 1]uint64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18,
}

// floatPow10 holds exact values: float64 represents every power of ten up to
// 10^22.
var floatPow10 = [maxPlaces + 1]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18,
}

// Decimal is an exact decimal number with up to 18 decimal places and a
// mantissa within ±(2⁶³−1). Create it with Parse, or with
// New from a mantissa and places; the zero value is 0.
//
// Equal numbers are equal values: compare them with == and use them as map
// keys. For the order use Cmp.
type Decimal struct {
	// The number is mant / 10^places. The representation is canonical: if
	// places > 0, mant does not end with a zero. mant is never MinInt64.
	mant   int64
	places uint8
}

// Cmp compares d and x: −1 if d < x, 0 if d == x, +1 if d > x. The comparison
// is exact for any numbers of decimal places.
//
//	slices.SortFunc(prices, dnum.Decimal.Cmp)
func (d Decimal) Cmp(x Decimal) int {
	if d.places == x.places {
		return cmp.Compare(d.mant, x.mant)
	}
	sign := d.Sign()
	if other := x.Sign(); sign != other {
		return cmp.Compare(sign, other)
	}
	// The signs are equal, and not 0: 0 has the same representation in d and x.
	// Compare the magnitudes brought to the same number of places.
	var dHi, xHi uint64
	dLo, xLo := d.magnitude(), x.magnitude()
	if d.places < x.places {
		dHi, dLo = bits.Mul64(dLo, pow10[x.places-d.places])
	} else {
		xHi, xLo = bits.Mul64(xLo, pow10[d.places-x.places])
	}
	return sign * cmp.Or(cmp.Compare(dHi, xHi), cmp.Compare(dLo, xLo))
}

// Sign returns −1 if d < 0, 0 if d == 0, +1 if d > 0.
func (d Decimal) Sign() int {
	return cmp.Compare(d.mant, 0)
}

// Float64 returns the float64 nearest to d, the same one that
// strconv.ParseFloat returns for the text of d.
func (d Decimal) Float64() float64 {
	if d.places == 0 {
		return float64(d.mant)
	}
	if d.magnitude() <= maxFloatInt {
		// Both operands are exact, so the division rounds once.
		return float64(d.mant) / floatPow10[d.places]
	}
	var buf [24]byte // "-9223372036854775807e-18"
	b := strconv.AppendInt(buf[:0], d.mant, 10)
	b = append(b, 'e', '-')
	b = strconv.AppendUint(b, uint64(d.places), 10)
	f, _ := strconv.ParseFloat(string(b), 64) // cannot fail: the text is a number in range
	return f
}

// String returns d without an exponent and without zeros at the end:
// "44925.1", "-0.00000001", "0". Parse of the result returns d.
func (d Decimal) String() string {
	var buf [24]byte // "-0.000000000000000001"
	return string(d.append(buf[:0]))
}

func (d Decimal) append(b []byte) []byte {
	if d.places == 0 {
		return strconv.AppendInt(b, d.mant, 10)
	}
	if d.mant < 0 {
		b = append(b, '-')
	}
	magnitude, unit := d.magnitude(), pow10[d.places]
	b = strconv.AppendUint(b, magnitude/unit, 10)
	b = append(b, '.')
	end := len(b) + int(d.places)
	b = slices.Grow(b, int(d.places))[:end]
	for rest := magnitude % unit; end > len(b)-int(d.places); rest /= 10 {
		end--
		b[end] = byte('0' + rest%10)
	}
	return b
}

func (d Decimal) magnitude() uint64 {
	if d.mant < 0 {
		return uint64(-d.mant)
	}
	return uint64(d.mant)
}
