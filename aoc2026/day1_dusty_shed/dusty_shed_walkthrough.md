# Day 1: Dusty Shed - Walkthrough

## Step 1 - Problem Summary

We get a long list of container IDs (one per line). Count how many times each ID appears, pick the three IDs with the highest counts, and multiply those three IDs together.

- Input: a list of integer IDs, one per line (puzzle input, about 2000 lines).
- Output: product of the three most frequent IDs.
- Only the set of top-3 IDs matters; their order does not change the product.

Example list (20 IDs):

```
57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 76
```

## Step 2 - Test Cases

| Case | Input | Expected | Rationale |
|------|-------|----------|-----------|
| Example | the 20-ID list above | 186276 | Top 3 are 57 (6x), 43 (4x), 76 (4x); 57 * 43 * 76 |
| Exactly 3 distinct, unequal counts | 5, 5, 5, 5, 3, 3, 8 | 120 | Only three IDs exist, so all of them are the top 3; 5 * 3 * 8 |
| Exactly 3 distinct, equal counts | 1, 2, 3 | 6 | All counts tie at 1; every ID is in the top 3; 1 * 2 * 3 |
| Repeated single ID | 9, 9, 9, 9 | 9 | Fewer than 3 distinct IDs; product of what exists |
| Tie straddling 3rd place | 1, 1, 2, 2, 3, 3, 4 | 6 | Counts 2, 2, 2, 1; tie broken by smaller ID -> 1, 2, 3 |
| Blank lines and whitespace | 1, (blank), 2, " 3 " | 6 | Blank lines skipped; surrounding spaces trimmed |
| Product beyond 32-bit | 100000 x3, 200000 x2, 300000 x1 | 6000000000000000 | Product needs 64-bit integers |

## Step 3 - Logical Solution

Intuition: this is a frequency-count problem. Count every ID, then rank the counts.

Pseudocode:

```
counts = empty map  (id -> number of occurrences)
for each line in the list:
    skip the line if it is blank after trimming spaces
    counts[id] += 1

pairs = list of (id, count) from counts
sort pairs by count, descending; on equal count, by id, ascending
product = 1
for the first min(3, length of pairs) pairs:
    product = product * id
return product
```

Alternative (no sort): keep a running top-3 by scanning the distinct pairs once and updating a 3-slot array, which avoids sorting the whole distinct set.

Product size: the product of three IDs can exceed 32-bit range, so use 64-bit integers.

## Step 4 - Dry Run

### Dry run on the example

Scan the list and tally counts:

| ID | Positions in list | Count |
|----|-------------------|-------|
| 57 | 1, 2, 4, 7, 15, 17 | 6 |
| 43 | 9, 11, 13, 19 | 4 |
| 76 | 5, 12, 18, 20 | 4 |
| 78 | 6, 10, 14 | 3 |
| 45 | 8, 16 | 2 |
| 55 | 3 | 1 |

Total = 6 + 4 + 4 + 3 + 2 + 1 = 20 (matches list length).

Ranking by count (descending): 57 (6), 43 (4), 76 (4), 78 (3), 45 (2), 55 (1).

Top 3 = 57, 43, 76. The 43/76 tie for 2nd/3rd does not change the answer, because both are inside the top 3. 78 (count 3) is correctly excluded.

Product: 57 * 43 * 76 = 2451 * 76 = **186276** (matches the expected result).

### Dry run on the other test cases

- `5, 5, 5, 5, 3, 3, 8`: counts 5:4, 3:2, 8:1. Top 3 = 5, 3, 8. Product = 120.
- `1, 2, 3`: counts 1:1, 2:1, 3:1. Top 3 = 1, 2, 3. Product = 6.
- `1, 1, 2, 2, 3, 3, 4`: counts 1:2, 2:2, 3:2, 4:1. Equal counts sort by smaller ID, so top 3 = 1, 2, 3. Product = 6.

## Step 5 - Implementation and Complexity

The solution is implemented in `dusty_shed.go` (following the pseudocode above, using a hash map for counts and a sort of the distinct IDs), and it is covered by table-driven tests in `dusty_shed_test.go` (all 7 cases pass).

The puzzle input is read through the repo's shared `ReadLines` helper and the result is printed from the root `main.go`.

**Result (redacted):** `[REDACTED]`

Cross-check: an independent count of the input file gives the same product, and the three most frequent IDs are clearly separated from the fourth (the 4th most frequent ID has fewer occurrences than the top 3), so the tie-break rule does not affect the real input.

| | Time | Space |
|---|------|-------|
| Counting with a map | O(N) | O(U) where N = number of IDs, U = distinct IDs |
| Sorting distinct pairs | O(U log U) | O(U) |
| Total | O(N + U log U) | O(U) |

Since U is at most N, this is O(N log N) in the worst case, and O(N) when the IDs are mostly repeats.

## Step 6 - Optimization Proposals

1. **Replace the full sort with a top-3 scan.** We only need three IDs, so after counting, a single pass over the distinct pairs can keep the best three in a small fixed array. This reduces the ranking step from O(U log U) to O(U) time and O(1) extra space.
2. **Skip the map when it is not needed.** Sorting the raw IDs first, then counting runs of equal values, avoids a hash map entirely, but it costs O(N log N) time. This is only worth it if memory is a concern, which it is not at this input size.
3. **Reduce allocations.** The counts map and pairs slice can be sized up front; for ~2000 lines this is negligible.

Proposal 1 is the only one that changes the asymptotic cost of the ranking step, so it is the candidate for Step 7.

## Step 7 - Recode (pending)

Not started. Waiting for confirmation on whether to apply proposal 1.

## Step 8 - Takeaways (pending)

Pending Step 7.
