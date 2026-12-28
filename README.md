# dnum

An exact decimal number for Go, made for the prices and quantities that exchanges send as text. Built only on the standard library.

```go
price, err := dnum.Parse("44925.10") // or a []byte, without copying
if err != nil {
	log.Fatal(err)
}
same, _ := dnum.Parse("44925.1")

fmt.Println(price)           // 44925.1
fmt.Println(price == same)   // true
fmt.Println(price.Float64()) // 44925.1 as a float64
```

## Status

Under development on branch `alpha`; the API may change.

## Why

- **`float64` is not exact.** `0.1 + 0.2 != 0.3`, so prices cannot be compared reliably.
- **Text is exact but awkward.** `"1.10"` and `"1.1"` are different strings, and `"9" > "10"`.
- **One fixed scale does not fit.** With 8 decimal places an `int64` ends at 92 billion, while the daily volume of a cheap coin is trillions.

A `Decimal` is an `int64` mantissa with its own number of decimal places: `44925.10` is `449251` with one place.

## Features

- **Exact.** Nothing is ever rounded: a number that does not fit is an error, never a nearby value.
- **`==` works.** Every number has exactly one representation, so `1.10 == 1.1`, and a `Decimal` can be a map key.
- **No allocations** in `Parse`, `New`, `Parts`, `Cmp`, `Sign` and `Float64`. A value takes 16 bytes and holds no pointers.
- **The zero value is 0.**

## Installation

Go 1.27 or later.

```sh
go get github.com/pequin/dnum@alpha
```

## API

| | |
|---|---|
| `Parse(text)` | reads a `string` or a `[]byte` |
| `New(mant, places)` | mant / 10^places: `New(4492510, 2)` is `44925.1` |
| `d.Parts()` | the mantissa and the places, for binary formats; `New` of them returns `d` |
| `d.Cmp(x)` | −1, 0 or +1; exact for any numbers of places. Sort with `slices.SortFunc(prices, dnum.Decimal.Cmp)` |
| `d.Sign()` | −1, 0 or +1 |
| `d.Float64()` | the nearest `float64`, the same one that `strconv.ParseFloat` gives |
| `d.String()` | the shortest text without an exponent; `Parse` of it returns `d` |
| `d.AppendText(b)`, `d.MarshalText()`, `d.UnmarshalText(b)` | the same text for `encoding/json` and other encoders |

`Parse` accepts the JSON number grammar, exponents included (`1e-05`), and nothing around it.

| Error | Meaning |
|---|---|
| `ErrSyntax` | the text is not a number: empty, `+1`, `007`, `1.`, `NaN`, spaces, quotes |
| `ErrRange` | a number that needs more than 18 decimal places or a mantissa beyond ±(2⁶³−1); in `New` also negative places |

Zeros at the end do not count towards the limits: `1.00000000000000000000000` is `1`.

## JSON

`encoding/json` and `encoding/json/v2` write a `Decimal` as a string, also when it is a map key, and read it back:

```json
{"Price":"44925.1"}
```

It is a string, not a JSON number, because many readers keep JSON numbers in `float64` and would lose digits.

## Limitations

- **No arithmetic yet.** It will be added when something needs it.
- **The number of zeros is not kept.** `44925.10` prints as `44925.1`.
- **JSON strings only.** `encoding/json` does not read a `Decimal` from a number without quotes; see [JSON](#json).

## Testing

```sh
go test ./...
go test -run '^$' -fuzz FuzzParse -fuzztime 1m .
go test -run '^$' -fuzz FuzzNew -fuzztime 1m .
go test -run '^$' -fuzz FuzzCmp -fuzztime 1m .
```

The fuzz tests check `Parse`, `New`, `Cmp` and `Float64` against `encoding/json`, `math/big` and `strconv`.

## License

Apache License 2.0; see [LICENSE](LICENSE).
