package main

import (
	"strings"
	"testing"
)

func TestGCDAll(t *testing.T) {
	cases := []struct {
		name   string
		values []int64
		want   int64
	}{
		{"single", []int64{12}, 12},
		{"pair", []int64{12, 18}, 6},
		{"list", []int64{12, 18, 24}, 6},
		{"coprime", []int64{9, 28, 55}, 1},
		{"negatives", []int64{-12, 18}, 6},
		{"zero", []int64{0, 5}, 5},
		{"empty", nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gcdAll(tc.values); got != tc.want {
				t.Fatalf("gcdAll(%v) = %d, want %d", tc.values, got, tc.want)
			}
		})
	}
}

func TestLCMAll(t *testing.T) {
	cases := []struct {
		name   string
		values []int64
		want   int64
	}{
		{"single", []int64{7}, 7},
		{"pair", []int64{4, 6}, 12},
		{"list", []int64{12, 18, 24}, 72},
		{"negatives", []int64{-3, 5}, 15},
		{"zero", []int64{0, 5}, 0},
		{"empty", nil, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := lcmAll(tc.values)
			if err != nil {
				t.Fatalf("lcmAll(%v) returned error: %v", tc.values, err)
			}
			if got != tc.want {
				t.Fatalf("lcmAll(%v) = %d, want %d", tc.values, got, tc.want)
			}
		})
	}
}

func TestLCMAllOverflow(t *testing.T) {
	_, err := lcmAll([]int64{1 << 62, 3})
	if err == nil {
		t.Fatal("expected an overflow error")
	}
	if !strings.Contains(err.Error(), "overflow") {
		t.Fatalf("unexpected error text: %v", err)
	}
}

func TestParseArgs(t *testing.T) {
	values, err := parseArgs([]string{"12", "-18", "0"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	want := []int64{12, -18, 0}
	if len(values) != len(want) {
		t.Fatalf("got %d values, want %d", len(values), len(want))
	}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("value %d = %d, want %d", i, values[i], want[i])
		}
	}
}

func TestParseArgsRejectsWords(t *testing.T) {
	if _, err := parseArgs([]string{"12", "eighteen"}); err == nil {
		t.Fatal("expected an error for a non numeric word")
	}
}
