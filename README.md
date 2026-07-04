# gcdlcm-tool

A small Go utility for computing the greatest common divisor and least common multiple of an integer list. It is intended for classroom examples and quick shell checks, not for cryptographic work.

## Behavior

- Accepts one or more base-10 integers as command-line arguments.
- Reduces the list with `gcd` from left to right; the result is always non-negative.
- Computes `lcm` with an overflow check on `int64`.
- Treats any zero in the list as making the LCM zero.
- Rejects empty input and non-integer tokens with a non-zero exit status.
- Prints two stable lines: `gcd=<value>` and `lcm=<value>`.

## Usage

```sh
go run . 12 18 24
```

Expected output:

```text
gcd=6
lcm=72
```

Negative values are normalized before reduction:

```sh
go run . -12 18
```

```text
gcd=6
lcm=36
```

## Limits

- Values are parsed as signed 64-bit integers.
- LCM overflow returns an error instead of wrapping.
- The tool does not read from stdin or files.
- Output formatting is deliberately fixed for simple diffing.

## Tests

```sh
go test ./...
```

The test suite covers zero, negative numbers, invalid tokens, and overflow reporting.
