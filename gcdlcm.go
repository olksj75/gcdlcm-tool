package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// errOverflow is returned when the running lcm no longer fits in an int64.
var errOverflow = errors.New("lcm overflows int64")

// parseArgs converts the raw command line words into int64 values.
func parseArgs(raw []string) ([]int64, error) {
	values := make([]int64, 0, len(raw))
	for _, word := range raw {
		n, err := strconv.ParseInt(word, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not an integer", word)
		}
		values = append(values, n)
	}
	return values, nil
}

// magnitude returns the absolute value of n as an unsigned integer so that
// math.MinInt64 does not wrap around.
func magnitude(n int64) uint64 {
	if n < 0 {
		return uint64(-(n + 1)) + 1
	}
	return uint64(n)
}

// gcdU is the Euclidean algorithm over unsigned values.
func gcdU(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// gcdAll folds the gcd over every value in the slice. An empty slice yields 0.
func gcdAll(values []int64) int64 {
	var acc uint64
	for _, v := range values {
		acc = gcdU(acc, magnitude(v))
		if acc == 1 {
			break
		}
	}
	return int64(acc)
}

// lcmAll folds the lcm over every value. A zero anywhere makes the result 0.
func lcmAll(values []int64) (int64, error) {
	acc := uint64(1)
	limit := uint64(math.MaxInt64)
	for _, v := range values {
		x := magnitude(v)
		if x == 0 {
			return 0, nil
		}
		acc /= gcdU(acc, x)
		if acc > limit/x {
			return 0, errOverflow
		}
		acc *= x
	}
	return int64(acc), nil
}
