package day1_dusty_shed

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// idCount pairs a container ID with how many times it appears.
type idCount struct {
	id    int64
	count int
}

// DustyShed1 counts how often each container ID appears in ids and returns the
// product of the three most frequent IDs.
//
// Blank lines are ignored. If there are fewer than three distinct IDs, the
// product of all of them is returned. Ties in count are broken by the smaller
// ID so the result is deterministic.
func DustyShed1(ids []string) int64 {
	return productOfTopThree(ids, func(a, b idCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count) // most frequent first
		}
		return cmp.Compare(a.id, b.id)
	})
}

// DustyShed2 returns the product of the three least frequent container IDs.
//
// Blank lines are ignored. If there are fewer than three distinct IDs, the
// product of all of them is returned. Ties in count are broken by the smaller
// ID so the result is deterministic.
func DustyShed2(ids []string) int64 {
	return productOfTopThree(ids, func(a, b idCount) int {
		if a.count != b.count {
			return cmp.Compare(a.count, b.count) // least frequent first
		}
		return cmp.Compare(a.id, b.id)
	})
}

// productOfTopThree counts the IDs and multiplies the three pairs that rank
// first under cmpFn (a negative result means a ranks before b). It keeps only
// the best three seen so far in a small sorted array, so no full sort of the
// distinct IDs is needed.
func productOfTopThree(ids []string, cmpFn func(a, b idCount) int) int64 {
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

	top := make([]idCount, 0, 3) // best first, at most 3 entries
	for id, count := range counts {
		c := idCount{id: id, count: count}
		if len(top) == 3 && cmpFn(c, top[2]) >= 0 {
			continue // not better than the worst entry kept so far
		}
		if len(top) < 3 {
			top = append(top, c)
		} else {
			top[2] = c // replace the worst entry
		}
		// move the new entry up into its sorted position
		for i := len(top) - 1; i > 0 && cmpFn(top[i], top[i-1]) < 0; i-- {
			top[i], top[i-1] = top[i-1], top[i]
		}
	}

	product := int64(1)
	for _, p := range top {
		product *= p.id
	}
	return product
}
