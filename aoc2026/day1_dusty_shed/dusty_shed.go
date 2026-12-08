package day1_dusty_shed

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// DustyShed counts how often each container ID appears in ids and returns the
// product of the three most frequent IDs.
//
// Blank lines are ignored. If there are fewer than three distinct IDs, the
// product of all of them is returned. Ties in count are broken by the smaller
// ID so the result is deterministic.
func DustyShed(ids []string) int64 {
	counts := make(map[int64]int)
	for _, line := range ids {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			panic(fmt.Sprintf("invalid container ID %q: %v", line, err))
		}
		counts[id]++
	}

	type idCount struct {
		id    int64
		count int
	}
	pairs := make([]idCount, 0, len(counts))
	for id, count := range counts {
		pairs = append(pairs, idCount{id: id, count: count})
	}

	// Most frequent first; on equal counts, smaller ID first.
	slices.SortFunc(pairs, func(a, b idCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count)
		}
		return cmp.Compare(a.id, b.id)
	})

	product := int64(1)
	for _, p := range pairs[:min(3, len(pairs))] {
		product *= p.id
	}
	return product
}
