package main

import (
	"fmt"
)

type Input struct {
	Limit   int64   `json:"limit"`
	Changes []int64 `json:"changes"`
}

// Balances replays gift card credits and redemptions while rejecting overdrafts.
func Balances(in Input) ([]int64, error) {
	var zero []int64
	if in.Limit <= 0 {
		return zero, fmt.Errorf("invalid limit")
	}
	out := []int64{}
	var bal int64
	for i, x := range in.Changes {
		if x > in.Limit-bal || x < -bal {
			return zero, fmt.Errorf("limit breach at entry %d", i)
		}
		bal += x
		out = append(out, bal)
	}
	return out, nil
}
