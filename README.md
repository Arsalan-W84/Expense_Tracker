# Go Practice Task: Expense Tracker

A small, test-driven exercise to practice Go fundamentals as you move over from TypeScript.

**Your job:** make all the tests in `main_test.go` pass by implementing the function stubs in `main.go`.

## What you'll practice

| Concept | Where |
|---|---|
| Values, variables, zero values | `TotalSpent`, `HighestExpense` |
| Conditionals (`if`, `switch`) | `Classify`, `IsValidCategory`, `NewExpense` |
| Loops (`for`, `range`) | `TotalSpent`, `FilterByCategory`, `RemoveExpense` |
| Functions, multiple returns | `NewExpense`, `HighestExpense`, `RemoveExpense` |
| Variadic functions | `Average` |
| Custom types and structs | `Category`, `Expense` |
| Slices (`append`, `make`, `len`) | `FilterByCategory`, `RemoveExpense` |
| Maps | `TotalByCategory` |
| Errors (`errors.Is`, sentinel errors) | `NewExpense` |
| Formatting (`fmt.Sprintf`) | `FormatExpense` |

## Project layout

```
expense-tracker/
├── go.mod          # module definition (don't edit)
├── main.go         # types + function stubs: YOU EDIT THIS
├── main_test.go    # the tests: read these, don't edit them
└── README.md
```

## How to work

1. Make sure Go is installed (`go version`, 1.21 or newer).
2. From the project folder, run the tests:
   ```bash
   go test ./...
   ```
   Everything fails right now. That's the **red** stage.
3. Pick **one** function, read its test in `main_test.go`, and implement it.
4. Run just that test to focus:
   ```bash
   go test -run TestClassify -v
   ```
5. Repeat until `go test ./...` prints `ok`. That's **green**.

Useful commands:

```bash
go test ./... -v        # verbose, shows every subtest
go vet ./...            # catches common mistakes
gofmt -l .              # lists files that aren't formatted (gofmt -w . fixes them)
go run .                # runs main()
```

**Rules**

- Don't edit `main_test.go`. The tests are the spec.
- Don't change the types, constants, error variables, or function signatures.
- Use only the standard library. `fmt` and `errors` are already imported; you shouldn't need anything else.
- Suggested order: the functions below are listed from easiest to hardest.

## Requirements

### 1. `IsValidCategory(c Category) bool`
Return `true` only for `Food`, `Transport`, `Entertainment` and `Bills`. Matching is case-sensitive (`"Food"` is invalid). *Hint: a `switch` with multiple values per `case` fits well.*

### 2. `Classify(amount float64) string`
| Amount | Result |
|---|---|
| less than 20 | `"small"` |
| 20 up to (but not including) 100 | `"medium"` |
| 100 or more | `"large"` |

### 3. `TotalSpent(expenses []Expense) float64`
Return the sum of all `Amount` values. An empty or `nil` slice returns `0`.

### 4. `Average(amounts ...float64) float64`
A **variadic** function: callable as `Average(1, 2, 3)` or `Average(mySlice...)`. Return the mean. With no arguments, return `0`. Be careful: dividing by zero with floats gives `NaN`, not a panic.

### 5. `NewExpense(id int, description string, amount float64, category Category) (Expense, error)`
Validate **in this order** and return a zero-value `Expense{}` together with the matching error:

1. `description == ""` → `ErrEmptyDescription`
2. `amount <= 0` → `ErrInvalidAmount`
3. category not valid (use `IsValidCategory`) → `ErrInvalidCategory`

If everything is fine, return the built `Expense` and `nil`.

### 6. `FilterByCategory(expenses []Expense, category Category) []Expense`
Return only the matching expenses, **in their original order**. If nothing matches, return an empty result. Don't modify the input slice.

### 7. `TotalByCategory(expenses []Expense) map[Category]float64`
Return a map of category → total amount. Only categories that actually appear are included. For empty input, return an **empty, non-nil** map (writing to a `nil` map panics in Go, so use `make`).

### 8. `HighestExpense(expenses []Expense) (Expense, bool)`
Return the expense with the largest `Amount` and `true`. On a tie, the **first** one wins. For an empty slice, return `Expense{}` and `false`.

### 9. `RemoveExpense(expenses []Expense, id int) ([]Expense, bool)`
Return a **new** slice without the expense matching `id`, keeping the order of the rest, and `true`. If the ID isn't found, return the same expenses (unchanged) and `false`.

> ⚠️ The test checks that the **original slice is not modified**. Slices share underlying arrays in Go, so think carefully about how you build the result. This is one of the most important gotchas to understand.

### 10. `FormatExpense(e Expense) string`
Format as `#<ID> <Description> $<Amount with 2 decimals> [<category>]`. For example:

```
#1 Lunch $12.50 [food]
#42 Electricity $120.00 [bills]
```

*Hint: `fmt.Sprintf` with `%d`, `%s`, and `%.2f`.*

## Bonus (optional, no tests)

Once everything is green, use `main()` to:

1. Create 5 or more expenses with `NewExpense` (handle the errors properly with `if err != nil`).
2. Print each one with `FormatExpense`.
3. Print the total, the average, and the highest expense.
4. Print the per-category totals by looping over the map. Notice the iteration order is random in Go. Can you print them in a stable order (hint: collect and sort the keys)?
5. Add your own test for a case you think is missing.

## TypeScript → Go cheat sheet

| TypeScript | Go |
|---|---|
| `const x = 5` / `let x = 5` | `const x = 5` / `x := 5` |
| `for (const e of list)` | `for _, e := range list` |
| `array.push(x)` | `list = append(list, x)` |
| `Record<string, number>` | `map[string]float64` (create with `make`) |
| `interface Expense {...}` | `type Expense struct {...}` |
| `throw` / `try-catch` | return an `error` as the last value, check `if err != nil` |
| `undefined` / `null` | zero values (`0`, `""`, `false`, `nil`) |
| `(a, b) => ...` returning a tuple | multiple return values: `func f() (int, bool)` |

Good luck, and read the failure messages carefully. Go's test output tells you exactly what it expected and what it got.