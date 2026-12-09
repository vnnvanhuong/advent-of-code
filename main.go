package main

import (
	"fmt"

	"nguyenvanhuong.vn/adventofcode/aoc2025"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day1_secret_entrance"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day2_gift_shop"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day3_lobby"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day4_printing_department"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day5_cafeteria"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day6_trash_compactor"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day7_laboratory"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day8_playground"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day9_movie_theater"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day10_factory"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day11_reactor"
	// "nguyenvanhuong.vn/adventofcode/aoc2025/day12_christmas_tree_farm"
	"nguyenvanhuong.vn/adventofcode/aoc2026/day1_dusty_shed"
)

func main() {
	fmt.Println("Hello, Advent of Code 2026!")

	// rotations := aoc2025.ReadLines("aoc2025/day1_secret_entrance/secret_entrance.txt")
	// fmt.Println("Secret Entrance 1:", day1_secret_entrance.SecretEntrance1(rotations))
	// fmt.Println("Secret Entrance 2:", day1_secret_entrance.SecretEntrance2(rotations))

	// ranges := day2_gift_shop.GiftShopInput("aoc2025/day2_gift_shop/gift_shop.txt")
	// fmt.Println("Gift Shop 1:", day2_gift_shop.GiftShop1(ranges))
	// fmt.Println("Gift Shop 2", day2_gift_shop.GiftShop2(ranges))

	// banks := aoc2025.ReadLines("aoc2025/day3_lobby/lobby.txt")
	// fmt.Println("Lobby 1:", day3_lobby.Lobby1(banks))
	// fmt.Println("Lobby 2:", day3_lobby.Lobby2(banks))

	// grid := aoc2025.ReadLines("aoc2025/day4_printing_department/printing_department.txt")
	// fmt.Println("Printing Department 1:", day4_printing_department.PrintingDepartment(grid))
	// fmt.Println("Printing Department 2:", day4_printing_department.PrintingDepartment2(grid))

	// cafRanges, cafIDs := day5_cafeteria.CafeteriaInput("aoc2025/day5_cafeteria/cafeteria.txt")
	// fmt.Println("Cafeteria 1:", day5_cafeteria.Cafeteria(cafRanges, cafIDs))
	// fmt.Println("Cafeteria 2:", day5_cafeteria.Cafeteria2(cafRanges))

	// worksheet := aoc2025.ReadLines("aoc2025/day6_trash_compactor/trash_compactor.txt")
	// fmt.Println("Trash Compactor 1:", day6_trash_compactor.TrashCompactor(worksheet))
	// fmt.Println("Trash Compactor 2:", day6_trash_compactor.TrashCompactor2(worksheet))

	// manifold := aoc2025.ReadLines("aoc2025/day7_laboratory/laboratory.txt")
	// fmt.Println("Laboratory 1:", day7_laboratory.Laboratory(manifold))
	// fmt.Println("Laboratory 2:", day7_laboratory.Laboratory2(manifold))

	// boxes := aoc2025.ReadLines("aoc2025/day8_playground/playground.txt")
	// fmt.Println("Playground 1:", day8_playground.Playground(boxes, 1000))
	// fmt.Println("Playground 2:", day8_playground.Playground2(boxes))

	// movieTheaterInput := aoc2025.ReadLines("aoc2025/day9_movie_theater/movie_theater.txt")
	// fmt.Println("Movie Theater 1:", day9_movie_theater.MovieTheater(movieTheaterInput))
	// fmt.Println("Movie Theater 2:", day9_movie_theater.MovieTheater2(movieTheaterInput))

	// factoryInput := aoc2025.ReadLines("aoc2025/day10_factory/factory.txt")
	// fmt.Println("Factory 1:", day10_factory.Factory(factoryInput))
	// fmt.Println("Factory 2:", day10_factory.Factory2(factoryInput))

	// reactorLines := aoc2025.ReadLines("aoc2025/day11_reactor/reactor.txt")
	// fmt.Println("Reactor 1:", day11_reactor.ReactorFromLines(reactorLines))
	// fmt.Println("Reactor 2:", day11_reactor.Reactor2FromLines(reactorLines))

	// christmasLines := aoc2025.ReadLines("aoc2025/day12_christmas_tree_farm/christmas_tree_farm.txt")
	// fmt.Println("Christmas Tree Farm:", day12_christmas_tree_farm.ChristmasTreeFarmFromLines(christmasLines))

	dustyShedLines := aoc2025.ReadLines("aoc2026/day1_dusty_shed/input.txt")
	fmt.Println("Dusty Shed 1:", day1_dusty_shed.DustyShed1(dustyShedLines))
	fmt.Println("Dusty Shed 2:", day1_dusty_shed.DustyShed2(dustyShedLines))
}
