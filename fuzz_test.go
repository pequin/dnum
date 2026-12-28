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
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

// oracle is Parse written the slow and obvious way: encoding/json decides what
// a number is, math/big what its value is.
func oracle(text string) (Decimal, error) {
	if text == "" || !strings.ContainsRune("-0123456789", rune(text[0])) ||
		strings.ContainsAny(text, " \t\r\n") || !json.Valid([]byte(text)) {
		return Decimal{}, ErrSyntax
	}
	r, ok := new(big.Rat).SetString(text)
	if !ok {
		return Decimal{}, errors.New("math/big refused a valid number")
	}
	ten := big.NewRat(10, 1)
	for places := range uint8(maxPlaces + 1) {
		if r.IsInt() {
			if m := r.Num(); m.IsInt64() && m.Int64() != math.MinInt64 {
				return Decimal{m.Int64(), places}, nil
			}
			return Decimal{}, ErrRange
		}
		r.Mul(r, ten)
	}
	return Decimal{}, ErrRange
}

// slow reports that the exponent of text is too large to expand in math/big.
func slow(text string) bool {
	_, exponent, found := strings.Cut(strings.ToLower(text), "e")
	return found && len(strings.TrimLeft(exponent, "+-0")) > 3
}

func FuzzParse(f *testing.F) {
	for _, text := range []string{
		"0", "-0.0", "44925.10", "1e-05", "9223372036854775807", "-9223372036854775808", "0.0000000000000000001",
		"100000000000000000000e-20", "1.5E+3", "007", "1.", ".1", "", "-", "1e", "92233720368.54775807",
	} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		got, err := Parse(text)
		if fromBytes, err2 := Parse([]byte(text)); fromBytes != got || err2 != err {
			t.Fatalf("Parse(%q): string %v, %v; bytes %v, %v", text, got, err, fromBytes, err2)
		}
		if !slow(text) {
			if want, wantErr := oracle(text); got != want || err != wantErr {
				t.Fatalf("Parse(%q) = %+v, %v; want %+v, %v", text, got, err, want, wantErr)
			}
		}
		if err != nil {
			return
		}
		if again, err := Parse(got.String()); err != nil || again != got {
			t.Fatalf("Parse(%q) = %+v, but its String %q gives %+v, %v", text, got, got, again, err)
		}
		want, err := strconv.ParseFloat(got.String(), 64)
		if f := got.Float64(); err != nil || f != want {
			t.Fatalf("%q: Float64() = %v, want %v, %v", text, f, want, err)
		}
	})
}

func FuzzNew(f *testing.F) {
	f.Add(int64(4492510), 2)
	f.Add(int64(math.MinInt64), 0)
	f.Add(int64(math.MaxInt64), 18)
	f.Add(int64(0), 19)
	f.Add(int64(1e18), -1)
	f.Fuzz(func(t *testing.T, mant int64, places int) {
		got, err := New(mant, places)
		if places < 0 || places > maxPlaces || mant == math.MinInt64 {
			if err != ErrRange || got != (Decimal{}) {
				t.Fatalf("New(%d, %d) = %+v, %v; want 0, ErrRange", mant, places, got, err)
			}
			return
		}
		want := mustParse(t, strconv.FormatInt(mant, 10)+"e-"+strconv.Itoa(places))
		if err != nil || got != want {
			t.Fatalf("New(%d, %d) = %+v, %v; want %+v", mant, places, got, err, want)
		}
		if again, err := New(got.Parts()); err != nil || again != got {
			t.Fatalf("New of the parts of %+v = %+v, %v", got, again, err)
		}
	})
}

func FuzzCmp(f *testing.F) {
	f.Add(int64(11), uint8(1), int64(110), uint8(2))
	f.Add(int64(math.MaxInt64), uint8(18), int64(math.MaxInt64), uint8(0))
	f.Add(int64(-1), uint8(18), int64(0), uint8(0))
	f.Add(int64(922337203685477580), uint8(0), int64(math.MaxInt64), uint8(1))
	f.Fuzz(func(t *testing.T, am int64, ap uint8, bm int64, bp uint8) {
		a, ar := build(t, am, ap)
		b, br := build(t, bm, bp)
		want := ar.Cmp(br)
		if got := a.Cmp(b); got != want {
			t.Fatalf("%v.Cmp(%v) = %d, want %d", a, b, got, want)
		}
		if got := b.Cmp(a); got != -want {
			t.Fatalf("%v.Cmp(%v) = %d, want %d", b, a, got, -want)
		}
		if (a == b) != (want == 0) {
			t.Fatalf("%v == %v is %v", a, b, a == b)
		}
	})
}

func build(t *testing.T, mant int64, places uint8) (Decimal, *big.Rat) {
	if mant == math.MinInt64 {
		mant++
	}
	text := strconv.FormatInt(mant, 10) + "e-" + strconv.Itoa(int(places%(maxPlaces+1)))
	r, _ := new(big.Rat).SetString(text)
	return mustParse(t, text), r
}
