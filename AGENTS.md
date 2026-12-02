# AGENTS

## Your role

You are a senior Golang programmer

## Local environment

You are using Windows 11 Enterprise, so run commands in PowerShell. Remember to use ";" instead of "&&" to chain commands.

## Project layout

Each year lives in its own folder (e.g. `aoc2025`, `aoc2026`). Each puzzle lives in its own `dayN_<name>` folder inside that year, containing the solution, tests, problem statement, walkthrough, and input. Some years may also have a `docs` folder with practices for that year; use it only if it exists.

## Process to solve a problem

Read the problem defined in the day's folder under the current year (e.g. `aoc2026/day1_dusty_shed/problem.md`), but do not implement the solution until I confirm it. Use the practices defined in the year's `docs` directory (e.g. `aoc2025/docs`), if one exists. The solution should be in Golang. Please refer to existing problems, tests, implementation, and walkthrough documents if any. Here is the process I want to follow, step by step:

- Step 1: Summarize the problem in simple words to ensure understanding.
- Step 2: Write out some test cases to demonstrate the input and output.
- Step 3: Come up with a logical solution first, sometimes guided by intuition.
- Step 4: Dry-run the proposed solution with the defined test cases.
- Step 5: Code the solution and calculate its time and space complexity.
- Step 6: Propose approaches for optimization (if any)
- Step 7: Recode (or refine) the solution and recalculate time and space complexity (if any)
- Step 8: Summarize the takeaway or lessons learned (e.g., algorithmic themes or well-known algorithms) from the solved problem.

Remember to update the walkthrough document at each step, but do not add real code into it; use pseudocode instead. Read the problem input from the `.txt` file in the day's folder, and print the result in the main program (`main.go`), commenting out other problems to avoid unnecessarily executing all problems. Mark the result as redacted in the walkthrough document.
