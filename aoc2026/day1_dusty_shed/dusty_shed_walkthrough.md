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

## Step 7 - Recode (top-3 scan)

Applied proposal 1 from Step 6. The sort is replaced by a 3-slot array kept in rank order. Part One and Part Two share this helper, so both use the top-3 scan now; see Part Two Step 7 for the pseudocode and complexity. Part One's results are unchanged (**[REDACTED]**), and all 7 of its tests still pass.

Complexity after recode: O(N) time, O(U) space (dominated by the counts map).

## Step 8 - Takeaways

1. **Frequency counting is the core pattern.** Turning a list into a map of counts answers many "most/least common" questions. Once counted, the ranking is a separate, simple step.
2. **Separate counting from ranking.** Part Two reused Part One's counting unchanged; only the comparator flipped from most frequent to least frequent. Designing the helper around a comparator made the second part almost free.
3. **Top-k selection does not need a full sort.** When k is a small constant, a fixed-size array (or a size-k heap) gives O(n) instead of O(n log n). This is the same idea behind heap-based top-k and quickselect.
4. **Specify tie-breaking explicitly.** Ties only matter at the cutoff. Defining a deterministic rule (smaller ID first) keeps the code deterministic; the real input has no tie at the cutoff, so the rule does not change the answer.
5. **Watch integer width.** The product of three IDs can exceed 32 bits, so 64-bit integers are needed.
6. **Verify with an independent method.** An independent PowerShell count matched both answers, which is a cheap guard against off-by-one or parsing bugs.

Well-known themes: frequency tables (hash map counting), partial selection / top-k, and comparator-driven ordering.

---

# Part Two - Walkthrough (restarted from Step 1)

## Part Two Step 1 - Problem Summary

Same list of container IDs as Part One. Count how many times each ID appears, pick the three IDs with the lowest counts, and multiply those three IDs together.

- Part One picked the three most frequent IDs; Part Two picks the three least frequent IDs.
- Every ID in the list appears at least once, so the least frequent IDs are the ones that appear only a few times (never zero).
- Only the set of three IDs matters; their order does not change the product.

Example list (same 20 IDs): counts are 57:6, 43:4, 76:4, 78:3, 45:2, 55:1. The three least common IDs are 55, 45 and 78, and 55 * 45 * 78 = **193050**.

## Part Two Step 2 - Test Cases

| Case | Input | Expected | Rationale |
|------|-------|----------|-----------|
| Example | the 20-ID list above | 193050 | Least common are 55 (1x), 45 (2x), 78 (3x) |
| Exactly 3 distinct, unequal counts | 5, 5, 5, 5, 3, 3, 8 | 120 | Only three IDs exist, so all are the least common; 8 * 3 * 5 |
| Exactly 3 distinct, equal counts | 1, 2, 3 | 6 | All counts tie at 1; all three are selected; 1 * 2 * 3 |
| Repeated single ID | 9, 9, 9, 9 | 9 | Fewer than 3 distinct IDs; product of what exists |
| Tie straddling 3rd place | 1, 1, 2, 2, 3, 3, 4 | 8 | Counts 1, 2, 2, 2; ID 4 is least common, then ties at 2 broken by smaller ID -> 4, 1, 2; 4 * 1 * 2 |

Note: the input file has no tie at the 3rd-least-common cutoff (count 2 contains only ID 963; count 3 starts next), so the tie rule does not affect the real answer.

## Part Two Step 3 - Logical Solution (candidate approaches)

Intuition: the counting from Part One is reusable. The only difference is which end of the ranking we read from.

Candidate A - sort ascending (reuse Part One):

```
counts = count each ID (same as Part One)
pairs = list of (id, count)
sort pairs by count, ascending; on equal count, by id, ascending
product = product of the ids in the first min(3, length) pairs
```

Candidate B - single pass for the three smallest counts (no sort):

```
counts = count each ID
keep a 3-slot array of best pairs (lowest counts seen so far)
for each (id, count) in counts:
    if fewer than 3 slots filled, or count beats the worst slot:
        replace the worst slot (ties broken by smaller id)
product = product of the ids in the filled slots
```

Candidate C - bucket by count (counts are never larger than N):

```
counts = count each ID
buckets[k] = list of IDs that appear exactly k times
collected = empty list
for k from 1 upward:
    for each id in buckets[k], sorted ascending:
        add id to collected
        if collected has 3 entries: stop
product = product of collected
```

Candidate C works because the answer always lives in the lowest-count buckets, so it never needs to look at the high-count IDs.

Trade-offs:

| Candidate | Time | Extra space | Notes |
|-----------|------|-------------|-------|
| A (sort ascending) | O(N + U log U) | O(U) | Simplest; same code as Part One with the comparator flipped |
| B (3-slot scan) | O(N + U) | O(1) beyond counts | Same idea as Part One's optimization proposal |
| C (bucket by count) | O(N) | O(N) | Linear; the bucket array is sized by the largest count |

## Part Two Step 4 - Dry Run

### Dry run on the example (Candidate A)

Counts sorted ascending: 55 (1), 45 (2), 78 (3), 43 (4), 76 (4), 57 (6).

Take the first three: 55, 45, 78. Product: 55 * 45 = 2475; 2475 * 78 = **193050** (matches the expected result).

### Dry run on the example (Candidate B)

"Worst" means the slot with the highest count (the least rare one kept so far). Scanning in first-appearance order:

- 57 (6): slots empty, fill slot 1 -> {57:6}
- 43 (4): fill slot 2 -> {57:6, 43:4}
- 76 (4): fill slot 3 -> {57:6, 43:4, 76:4}
- 78 (3): slots full; worst is 57 (6) and 3 < 6, so replace 57 -> {43:4, 76:4, 78:3}
- 45 (2): worst is 43 or 76 (4), replace 43 -> {76:4, 78:3, 45:2}
- 55 (1): worst is 76 (4), replace it -> {78:3, 45:2, 55:1}

Product = 78 * 45 * 55 = **193050**.

### Dry run on the example (Candidate C)

Buckets: 1 -> [55], 2 -> [45], 3 -> [78], 4 -> [43, 76], 6 -> [57].

Walk k = 1, 2, 3: collect 55, 45, 78 -> stop. Product = 193050.

### Dry run on the other test cases

- `5, 5, 5, 5, 3, 3, 8`: counts 5:4, 3:2, 8:1. All three IDs selected; product = 120.
- `1, 2, 3`: counts 1:1, 2:1, 3:1. All three selected; product = 6.
- `1, 1, 2, 2, 3, 3, 4`: buckets 1 -> [4], 2 -> [1, 2, 3]. Collect 4, then 1, 2 (smaller ids first). Product = 8.

## Part Two Step 5 - Implementation and Complexity

Approach A was chosen (sort ascending). The code is in `dusty_shed.go` as `DustyShed2`. Part One (`DustyShed1`) and Part Two now share one helper that counts IDs and sorts the distinct (id, count) pairs; only the comparator differs (most frequent first vs. least frequent first). All 7 Part Two test cases pass, in addition to the 7 Part One cases.

The root `main.go` prints both parts for the input file.

**Result (redacted):** `[REDACTED]`

Cross-check: the three least frequent IDs in the input are the ones with the lowest counts (count 1, count 1, count 2), and the next count is 3, so there is no tie at the cutoff.

| | Time | Space |
|---|------|-------|
| Counting with a map | O(N) | O(U) |
| Sorting distinct pairs | O(U log U) | O(U) |
| Total | O(N + U log U) | O(U) |

Same complexity as Part One, because both parts share the same counting and sorting work.

## Part Two Step 6 - Optimization Proposals

1. **Top-3 scan instead of full sort (candidate B).** Only three IDs are needed, so keep a 3-slot array sorted by rank. For each distinct ID, skip it if it does not beat the worst slot; otherwise overwrite the worst slot and move the new entry into its sorted position. This drops the ranking step from O(U log U) to O(U) with O(1) extra space.
2. **Bucket by count (candidate C).** Counts never exceed N, so IDs can be grouped by count and read from the lowest bucket upward until three are collected. This is O(N) overall, but it needs an array of size up to N, which is more memory than the top-3 scan needs.
3. **Count without a hash map.** Sorting the raw IDs and counting runs avoids the map but costs O(N log N). This is not worth it at this input size.

Proposal 1 is the best trade-off: it keeps O(1) extra space and removes the sort. Proposal 2 has a better bound only in theory, because the bucket array is larger than the top-3 array. At ~500 distinct IDs, the sort itself is negligible, so the gain is mostly asymptotic.

## Part Two Step 7 - Recode (top-3 scan)

Implemented proposal 1. The sort is replaced by a 3-slot array kept in rank order, and the counting and ranking logic is shared by both parts through one helper.

Note: Part One (`DustyShed1`) uses the same helper, so it also uses the top-3 scan now. Its results are unchanged, and all 7 Part One tests still pass.

Pseudocode:

```
top = empty list (max 3 entries, best first)
for each (id, count) in counts:
    if top is full and (id, count) does not beat top[2]:
        skip
    if top is not full:
        append (id, count) to top
    else:
        replace top[2] with (id, count)
    while the new entry beats the entry before it in top:
        swap them
product = product of the ids in top
```

Complexity after recode:

| | Time | Space |
|---|------|-------|
| Counting with a map | O(N) | O(U) |
| Top-3 scan over U distinct IDs | O(U) (constant work per ID: at most 3 comparisons) | O(1) beyond the counts map |
| Total | O(N) | O(U) |

The ranking step no longer depends on U log U, so the whole algorithm is linear in the input size.

Result unchanged: Part Two is still **[REDACTED]**. The full result is printed by `main.go`.

## Part Two Step 8 - Takeaways

1. **Reversing the question is often just reversing the comparator.** "Least common" reused Part One's counting and top-3 selection; only the sort direction changed.
2. **Edge cases come from the ends of the ranking.** For least common, IDs that appear only once dominate the answer, so the cutoff and tie rules matter there more than in Part One. Checking the actual distribution of the input (the counts around the cutoff) showed no tie, so the answer is safe.
3. **Pick the approach by the constraint, not the habit.** Sorting, a top-3 scan and bucketing all give correct answers here; the top-3 scan was chosen because it keeps the extra space constant and needs no sort.

Well-known themes: the same frequency-table and top-k pattern as Part One, applied to the opposite end of the ranking.
