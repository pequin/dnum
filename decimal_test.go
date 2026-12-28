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
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"
)

func mustParse(t testing.TB, text string) Decimal {
	t.Helper()
	d, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return d
}

func TestParse(t *testing.T) {
	for _, c := range []struct {
		text string
		want Decimal
	}{
		{"0", Decimal{}},
		{"-0", Decimal{}},
		{"0.00000000", Decimal{}},
		{"-0.0", Decimal{}},
		{"0e999999999999999999999999", Decimal{}},
		{"1", Decimal{1, 0}},
		{"-1", Decimal{-1, 0}},
		{"10", Decimal{10, 0}},
		{"100200", Decimal{100200, 0}},
		{"44925.10", Decimal{449251, 1}},
		{"44925.00", Decimal{44925, 0}},
		{"0.00001200", Decimal{12, 6}},
		{"-0.05", Decimal{-5, 2}},
		{"100.001", Decimal{100001, 3}},
		{"1.000000000000000000000000000000", Decimal{1, 0}},
		{"0.000000000000000001", Decimal{1, 18}},
		{"0.0000000000000000010000", Decimal{1, 18}},

		{"1e-05", Decimal{1, 5}},
		{"1E+2", Decimal{100, 0}},
		{"1.5e1", Decimal{15, 0}},
		{"1.25e1", Decimal{125, 1}},
		{"1200e-2", Decimal{12, 0}},
		{"1e18", Decimal{1e18, 0}},
		{"0.00000000000000000000001e23", Decimal{1, 0}},
		{"100000000000000000000000e-23", Decimal{1, 0}},

		{"9223372036854775807", Decimal{math.MaxInt64, 0}},
		{"-9223372036854775807", Decimal{-math.MaxInt64, 0}},
		{"9.223372036854775807", Decimal{math.MaxInt64, 18}},
		{"9223372036854775807.000", Decimal{math.MaxInt64, 0}},
		{"9000000000000000001", Decimal{9000000000000000001, 0}},

		// Seen in Binance data on 2026-12-23.
		{"92233720368.54775807", Decimal{math.MaxInt64, 8}}, // maxPosition of LUNCBUSD
		{"5973995260035.00", Decimal{5973995260035, 0}},     // volume of PEPEUSDT
	} {
		got, err := Parse(c.text)
		if err != nil || got != c.want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", c.text, got, err, c.want)
		}
		if got, err := Parse([]byte(c.text)); err != nil || got != c.want {
			t.Errorf("Parse([]byte(%q)) = %+v, %v; want %+v", c.text, got, err, c.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, c := range []struct {
		want  error
		texts []string
	}{
		{ErrSyntax, []string{
			"", "-", "+", ".", "e", "-.", "+1", "--1", ".5", "-.5", "5.", "5.e1", "1.2.3", "1..2",
			"00", "007", "-01", "00.1", "1e", "1e+", "1e-", "1e1.5", "1e1e1", "1ee1", "e5",
			" 1", "1 ", "1,5", "1_000", "0x10", "NaN", "Inf", "-inf", "null", `"1"`, "1\x00", "١",
			// The syntax is reported even if the number is also out of range.
			"99999999999999999999x", "1e999x",
		}},
		{ErrRange, []string{
			"9223372036854775808", "-9223372036854775808", "9.223372036854775808",
			"18446744073709551616", "99999999999999999999", "100000000000000000001",
			"10000000000000000000", "1e19", "10e18", "1e400", "1e99999999999999999999999",
			"0.0000000000000000001", "1e-19", "1e-400", "-1e-99999999999999999999999",
			"1.0000000000000000001",
		}},
	} {
		for _, text := range c.texts {
			if got, err := Parse(text); !errors.Is(err, c.want) || got != (Decimal{}) {
				t.Errorf("Parse(%q) = %+v, %v; want 0, %v", text, got, err, c.want)
			}
		}
	}
}

func TestString(t *testing.T) {
	for _, c := range [][2]string{
		{"0", "0"},
		{"-0.0", "0"},
		{"44925.10", "44925.1"},
		{"-12.050", "-12.05"},
		{"0.00000001", "0.00000001"},
		{"-0.000000000000000001", "-0.000000000000000001"},
		{"-9.223372036854775807", "-9.223372036854775807"},
		{"-9223372036854775807", "-9223372036854775807"},
		{"1e18", "1000000000000000000"},
		{"100.001", "100.001"},
	} {
		if got := mustParse(t, c[0]).String(); got != c[1] {
			t.Errorf("Parse(%q).String() = %q, want %q", c[0], got, c[1])
		}
	}
	if got := (Decimal{}).String(); got != "0" {
		t.Errorf("zero value: %q", got)
	}
}

// TestOrder compares every pair of an ascending list in both directions.
func TestOrder(t *testing.T) {
	texts := []string{
		"-9223372036854775807", "-922337203685477580.7", "-10", "-9.99", "-1.000000000000000001", "-1",
		"-0.1", "-0.01", "-0.000000000000000001", "0", "0.000000000000000001", "0.01", "0.09", "0.1", "1",
		"1.000000000000000001", "9.223372036854775807", "9.99", "10", "922337203685477580.7",
		"9223372036854775806", "9223372036854775807",
	}
	list := make([]Decimal, len(texts))
	for i, text := range texts {
		list[i] = mustParse(t, text)
	}
	for i, a := range list {
		for j, b := range list {
			want := min(1, max(-1, i-j))
			if got := a.Cmp(b); got != want {
				t.Errorf("%v.Cmp(%v) = %d, want %d", a, b, got, want)
			}
			if (a == b) != (want == 0) {
				t.Errorf("%v == %v is %v", a, b, a == b)
			}
		}
		if want := a.Cmp(Decimal{}); a.Sign() != want {
			t.Errorf("%v.Sign() = %d, want %d", a, a.Sign(), want)
		}
	}
	shuffled := slices.Clone(list)
	slices.Reverse(shuffled)
	slices.SortFunc(shuffled, Decimal.Cmp)
	if !slices.Equal(shuffled, list) {
		t.Errorf("sorted: %v", shuffled)
	}
}

func TestFloat64(t *testing.T) {
	for _, text := range []string{
		"0", "0.1", "-0.3", "44925.10", "0.00000001", "9007199254740992", "9007199254740993",
		"900719925474099.3", "9.007199254740993", "9223372036854775807", "-9.223372036854775807",
		"92233720368.54775807", "0.000000000000000001", "1372371776.61909136",
	} {
		want, err := strconv.ParseFloat(text, 64)
		if err != nil {
			t.Fatal(err)
		}
		if got := mustParse(t, text).Float64(); got != want {
			t.Errorf("%s: Float64() = %v, want %v", text, got, want)
		}
	}
}

func TestMapKey(t *testing.T) {
	m := map[Decimal]string{mustParse(t, "1.10"): "level"}
	for _, text := range []string{"1.1", "1.1000", "11e-1", "0.11E1"} {
		if m[mustParse(t, text)] != "level" {
			t.Errorf("%s does not find 1.10", text)
		}
	}
}

func TestNoAllocations(t *testing.T) {
	text, raw := "92233720368.54775807", []byte("92233720368.54775807")
	a, b := mustParse(t, text), mustParse(t, "44925.1")
	var (
		d Decimal
		f float64
		n int
	)
	for name, fn := range map[string]func(){
		"Parse string":  func() { d, _ = Parse(text) },
		"Parse []byte":  func() { d, _ = Parse(raw) },
		"Parse error":   func() { d, _ = Parse(raw[:12]) },
		"New":           func() { d, _ = New(4492510, 2) },
		"Parts":         func() { _, n = a.Parts() },
		"Cmp":           func() { n += a.Cmp(b) },
		"Sign":          func() { n += a.Sign() },
		"Float64":       func() { f += b.Float64() },
		"Float64 exact": func() { f += a.Float64() },
	} {
		if got := testing.AllocsPerRun(100, fn); got != 0 {
			t.Errorf("%s: %v allocations", name, got)
		}
	}
	_, _, _ = d, f, n
}
