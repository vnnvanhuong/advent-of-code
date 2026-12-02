package day3_lobby_test

import (
	"testing"

	"nguyenvanhuong.vn/adventofcode/aoc2025/day3_lobby"
)

func TestLobby1(t *testing.T) {
	t.Run("example banks", func(t *testing.T) {
		banks := []string{
			"987654321111111",
			"811111111111119",
			"234234234234278",
			"818181911112111",
		}
		expected := 357
		actual := day3_lobby.PrefixSumLobby1(banks)
		if actual != expected {
			t.Errorf("expected %d, got %d", expected, actual)
		}
	})

	t.Run("single short bank", func(t *testing.T) {
		banks := []string{"12"} // only two batteries, output 12
		expected := 12
		actual := day3_lobby.PrefixSumLobby1(banks)
		if actual != expected {
			t.Errorf("expected %d, got %d", expected, actual)
		}
	})

	t.Run("edge cases", func(t *testing.T) {
		// empty and single-digit banks should contribute 0
		tests := []struct {
			banks    []string
			expected int
		}{
			{[]string{""}, 0},
			{[]string{"5"}, 0},
		}
		for _, tt := range tests {
			actual := day3_lobby.PrefixSumLobby1(tt.banks)
			if actual != tt.expected {
				t.Errorf("banks %v expected %d got %d", tt.banks, tt.expected, actual)
			}
		}
	})
}

func TestLobby1BruteForce(t *testing.T) {
	t.Run("example banks", func(t *testing.T) {
		banks := []string{
			"987654321111111",
			"811111111111119",
			"234234234234278",
			"818181911112111",
		}
		expected := 357
		actual := day3_lobby.Lobby1(banks)
		if actual != expected {
			t.Errorf("expected %d, got %d", expected, actual)
		}
	})

	t.Run("single short bank", func(t *testing.T) {
		banks := []string{"12"}
		expected := 12
		actual := day3_lobby.Lobby1(banks)
		if actual != expected {
			t.Errorf("expected %d, got %d", expected, actual)
		}
	})

	t.Run("agrees with PrefixSum on all cases", func(t *testing.T) {
		cases := [][]string{
			{"987654321111111", "811111111111119", "234234234234278", "818181911112111"},
			{"12"},
			{"99"},
			{"19"},
			{"91"},
			{"123456789"},
		}
		for _, banks := range cases {
			brute := day3_lobby.Lobby1(banks)
			optimized := day3_lobby.PrefixSumLobby1(banks)
			if brute != optimized {
				t.Errorf("banks %v: Lobby1=%d, PrefixSum_Lobby1=%d", banks, brute, optimized)
			}
		}
	})
}

func TestLobby2(t *testing.T) {
	t.Run("example banks", func(t *testing.T) {
		banks := []string{
			"987654321111111",
			"811111111111119",
			"234234234234278",
			"818181911112111",
		}
		// expected results from problem description
		// 987654321111 + 811111111119 + 434234234278 + 888911112111
		expected := int64(3121910778619)
		actual := day3_lobby.Lobby2(banks)
		if actual != expected {
			t.Errorf("expected %d, got %d", expected, actual)
		}
	})

	t.Run("short banks",
		func(t *testing.T) {
			banks := []string{"12345678901", "123"} // both shorter than 12
			if day3_lobby.Lobby2(banks) != 0 {
				t.Errorf("expected 0 for undersized banks")
			}
		})

	t.Run("exactly twelve", func(t *testing.T) {
		banks := []string{"987654321012"} // should return itself
		expected := int64(987654321012)
		actual := day3_lobby.Lobby2(banks)
		if actual != expected {
			t.Errorf("expected %d got %d", expected, actual)
		}
	})
}
