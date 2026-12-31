package store

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// White-box check of the GF(256) Reed-Solomon core: any k of k+m
// shards must rebuild the data, for several (k, m) shapes including
// the CLI default 8+2 and the degenerate k=1.
func TestRSRoundTripAnyKErasures(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 8))
	for _, tc := range []struct{ k, m, drop int }{
		{8, 2, 2},
		{4, 1, 1},
		{4, 3, 3},
		{1, 2, 2},
		{2, 2, 2},
	} {
		shardSize := 257
		data := make([][]byte, tc.k)
		for i := range data {
			data[i] = make([]byte, shardSize)
			for j := range data[i] {
				data[i][j] = byte(rng.Uint32())
			}
		}
		parity, err := rsEncode(data, shardSize, tc.m)
		if err != nil {
			t.Fatalf("k=%d m=%d encode: %v", tc.k, tc.m, err)
		}
		all := append(append([][]byte{}, data...), parity...)

		// Drop the worst case: the first tc.drop data shards, plus
		// (in a second pass) a mix of data and parity shards.
		for _, dropIdx := range [][]int{
			rangeInts(tc.drop),
			dropMixed(tc.k, tc.m),
		} {
			available := make(map[int][]byte)
			for i, shard := range all {
				if contains(dropIdx, i) {
					continue
				}
				available[i] = shard
			}
			rebuilt, err := rsReconstruct(available, tc.k, tc.m, shardSize)
			if err != nil {
				t.Fatalf("k=%d m=%d drop=%v reconstruct: %v", tc.k, tc.m, dropIdx, err)
			}
			for i := range data {
				if !bytes.Equal(rebuilt[i], data[i]) {
					t.Fatalf("k=%d m=%d drop=%v shard %d mismatch", tc.k, tc.m, dropIdx, i)
				}
			}
		}

		// One erasure too many must fail, not guess.
		available := make(map[int][]byte)
		for i, shard := range all {
			if i < tc.m+1 {
				continue
			}
			available[i] = shard
		}
		if _, err := rsReconstruct(available, tc.k, tc.m, shardSize); err == nil {
			t.Fatalf("k=%d m=%d: reconstruct with %d shards succeeded", tc.k, tc.m, len(available))
		}
	}
}

func rangeInts(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func dropMixed(k, m int) []int {
	// Drop one data shard and (m-1) parity shards, when possible.
	out := []int{0}
	for p := 0; p < m-1; p++ {
		out = append(out, k+p)
	}
	if len(out) > m {
		out = out[:m]
	}
	return out
}
