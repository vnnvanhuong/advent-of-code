package day1_dusty_shed_test

import (
	"testing"

	"nguyenvanhuong.vn/adventofcode/aoc2026/day1_dusty_shed"
)

func TestDustyShed1(t *testing.T) {
	t.Run("test case 1: example", func(t *testing.T) {
		ids := []string{"57", "57", "55", "57", "76", "78", "57", "45",
			"43", "78", "43", "76", "43", "78", "57", "45", "57", "76", "43", "76"}
		var expected int64 = 186276
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 2: exactly 3 distinct, unequal counts", func(t *testing.T) {
		ids := []string{"5", "5", "5", "5", "3", "3", "8"}
		var expected int64 = 120
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 3: exactly 3 distinct, equal counts", func(t *testing.T) {
		ids := []string{"1", "2", "3"}
		var expected int64 = 6
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 4: fewer than 3 distinct IDs", func(t *testing.T) {
		ids := []string{"9", "9", "9", "9"}
		var expected int64 = 9
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 5: tie straddling 3rd place breaks by smaller ID", func(t *testing.T) {
		ids := []string{"1", "1", "2", "2", "3", "3", "4"}
		var expected int64 = 6 // counts 2,2,2,1 -> picks 1, 2, 3
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 6: blank lines and whitespace are ignored", func(t *testing.T) {
		ids := []string{"1", "", "2", " 3 ", ""}
		var expected int64 = 6
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 7: product exceeds 32-bit range", func(t *testing.T) {
		ids := []string{"100000", "100000", "100000", "200000", "200000", "300000"}
		var expected int64 = 6000000000000000 // 100000 * 200000 * 300000
		actual := day1_dusty_shed.DustyShed1(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})
}

func TestDustyShed2(t *testing.T) {
	t.Run("test case 1: example", func(t *testing.T) {
		ids := []string{"57", "57", "55", "57", "76", "78", "57", "45",
			"43", "78", "43", "76", "43", "78", "57", "45", "57", "76", "43", "76"}
		var expected int64 = 193050 // 55 (1x), 45 (2x), 78 (3x)
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 2: exactly 3 distinct, unequal counts", func(t *testing.T) {
		ids := []string{"5", "5", "5", "5", "3", "3", "8"}
		var expected int64 = 120
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 3: exactly 3 distinct, equal counts", func(t *testing.T) {
		ids := []string{"1", "2", "3"}
		var expected int64 = 6
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 4: fewer than 3 distinct IDs", func(t *testing.T) {
		ids := []string{"9", "9", "9", "9"}
		var expected int64 = 9
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 5: tie straddling 3rd place breaks by smaller ID", func(t *testing.T) {
		ids := []string{"1", "1", "2", "2", "3", "3", "4"}
		var expected int64 = 8 // counts 2,2,2,1 -> picks 4 (1x), then 1, 2 (2x)
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 6: blank lines and whitespace are ignored", func(t *testing.T) {
		ids := []string{"1", "", "2", " 3 ", ""}
		var expected int64 = 6
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})

	t.Run("test case 7: product exceeds 32-bit range", func(t *testing.T) {
		ids := []string{"100000", "100000", "100000", "200000", "200000", "300000"}
		var expected int64 = 6000000000000000 // 300000 (1x), 200000 (2x), 100000 (3x)
		actual := day1_dusty_shed.DustyShed2(ids)
		if actual != expected {
			t.Errorf("Expected: %d, Got: %d", expected, actual)
		}
	})
}
