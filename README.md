# gcdlcm-tool

Compute the greatest common divisor and least common multiple of a list of
integers. The values are read from the command line, the GCD is reported
first and the LCM second.

```sh
go run . 12 18 24
gcd=6 lcm=72
```

Pass `-json` for a JSON object and `-quiet` to print only the two numbers.
A zero anywhere in the list makes the LCM zero. Run the tests with
`go test ./...`.
