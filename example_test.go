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

package dnum_test

import (
	"errors"
	"fmt"
	"slices"

	"github.com/pequin/dnum"
)

func Example() {
	price, err := dnum.Parse("44925.10") // or a []byte, without copying
	if err != nil {
		fmt.Println(err)
		return
	}
	same, _ := dnum.Parse("44925.1")
	fmt.Println(price, price == same, price.Float64())
	// Output: 44925.1 true 44925.1
}

func ExampleDecimal_Cmp() {
	var prices []dnum.Decimal
	for _, text := range []string{"10", "9.99", "-0.5"} {
		d, _ := dnum.Parse(text)
		prices = append(prices, d)
	}
	slices.SortFunc(prices, dnum.Decimal.Cmp)
	fmt.Println(prices)
	// Output: [-0.5 9.99 10]
}

func ExampleNew() {
	price, err := dnum.New(4492510, 2)
	if err != nil {
		fmt.Println(err)
		return
	}
	mant, places := price.Parts()
	fmt.Println(price, mant, places)
	// Output: 44925.1 449251 1
}

func ExampleParse_errors() {
	_, err := dnum.Parse("1,5")
	fmt.Println(errors.Is(err, dnum.ErrSyntax))
	_, err = dnum.Parse("9223372036854775808")
	fmt.Println(errors.Is(err, dnum.ErrRange))
	// Output:
	// true
	// true
}
