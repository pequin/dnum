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
	jsonv2 "encoding/json/v2"
	"errors"
	"testing"
)

type trade struct {
	Price Decimal
	Fee   Decimal `json:",omitzero"`
	Book  map[Decimal]Decimal
}

func TestJSON(t *testing.T) {
	in := trade{
		Price: mustParse(t, "44925.10"),
		Book:  map[Decimal]Decimal{mustParse(t, "-0.050"): mustParse(t, "92233720368.54775807")},
	}
	const want = `{"Price":"44925.1","Book":{"-0.05":"92233720368.54775807"}}`

	for _, c := range []struct {
		name      string
		marshal   func(any) ([]byte, error)
		unmarshal func([]byte, any) error
	}{
		{"v1", json.Marshal, json.Unmarshal},
		{
			"v2",
			func(v any) ([]byte, error) { return jsonv2.Marshal(v) },
			func(b []byte, v any) error { return jsonv2.Unmarshal(b, v) },
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, err := c.marshal(in)
			if err != nil || string(b) != want {
				t.Fatalf("Marshal: %s, %v; want %s", b, err, want)
			}
			var out trade
			if err := c.unmarshal(b, &out); err != nil {
				t.Fatal(err)
			}
			if out.Price != in.Price || len(out.Book) != 1 || out.Book[mustParse(t, "-0.05")] != in.Book[mustParse(t, "-0.05")] {
				t.Errorf("Unmarshal: %+v, want %+v", out, in)
			}

			for text, want := range map[string]error{
				`{"Price":""}`:                    ErrSyntax,
				`{"Price":"1,5"}`:                 ErrSyntax,
				`{"Price":"9223372036854775808"}`: ErrRange,
			} {
				if err := c.unmarshal([]byte(text), new(trade)); !errors.Is(err, want) {
					t.Errorf("Unmarshal %s: %v, want %v", text, err, want)
				}
			}
			if err := c.unmarshal([]byte(`{"Price":1.5}`), new(trade)); err == nil {
				t.Error("a number without quotes is accepted")
			}
		})
	}

	// null: the documentation of UnmarshalText promises both results.
	v1, v2 := in, in
	if err := json.Unmarshal([]byte(`{"Price":null}`), &v1); err != nil || v1.Price != in.Price {
		t.Errorf("v1 null: %v, %v", v1.Price, err)
	}
	if err := jsonv2.Unmarshal([]byte(`{"Price":null}`), &v2); err != nil || v2.Price != (Decimal{}) {
		t.Errorf("v2 null: %v, %v", v2.Price, err)
	}
}

func TestUnmarshalTextError(t *testing.T) {
	d := mustParse(t, "1.5")
	if err := d.UnmarshalText([]byte("x")); err != ErrSyntax || d != mustParse(t, "1.5") {
		t.Errorf("%v, %v; want 1.5 unchanged and ErrSyntax", d, err)
	}
}

func TestAppendText(t *testing.T) {
	for _, text := range []string{"0", "-7", "44925.1", "-0.000000000000000001", "9.223372036854775807"} {
		d := mustParse(t, text)
		// Both without room and with it: the bytes before are kept.
		for _, room := range []int{0, 64} {
			b := append(make([]byte, 0, 2+room), "p="...)
			if got, err := d.AppendText(b); err != nil || string(got) != "p="+text {
				t.Errorf("AppendText(%s) with room %d: %q, %v", text, room, got, err)
			}
		}
	}
	d, buf := mustParse(t, "44925.1"), make([]byte, 0, 32)
	if n := testing.AllocsPerRun(100, func() { _, _ = d.AppendText(buf) }); n != 0 {
		t.Errorf("AppendText: %v allocations", n)
	}
}
