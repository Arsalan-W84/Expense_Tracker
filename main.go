package main

import (
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Types (provided for you - do not change)
// ---------------------------------------------------------------------------

// Category is a custom type built on top of string.
type Category string

const (
	Food          Category = "food"
	Transport     Category = "transport"
	Entertainment Category = "entertainment"
	Bills         Category = "bills"
)

// Expense is a single spending record.
type Expense struct {
	ID          int
	Description string
	Amount      float64
	Category    Category
}

// Sentinel errors (provided for you - return these from NewExpense).
var (
	ErrEmptyDescription = errors.New("description must not be empty")
	ErrInvalidAmount    = errors.New("amount must be greater than zero")
	ErrInvalidCategory  = errors.New("invalid category")
)

// ---------------------------------------------------------------------------
// Functions to implement (see README.md for the requirements of each one)
// ---------------------------------------------------------------------------

// IsValidCategory reports whether c is one of the four known categories.
func IsValidCategory(c Category) bool {
	// TODO
	return false
}

// NewExpense validates its inputs and builds an Expense.
func NewExpense(id int, description string, amount float64, category Category) (Expense, error) {
	// TODO
	return Expense{}, nil
}

// Classify labels an amount as "small", "medium" or "large".
func Classify(amount float64) string {
	// TODO
	return ""
}

// TotalSpent returns the sum of all expense amounts.
func TotalSpent(expenses []Expense) float64 {
	// TODO
	return 0
}

// Average returns the mean of the given amounts (0 if none are given).
func Average(amounts ...float64) float64 {
	// TODO
	return 0
}

// FilterByCategory returns only the expenses that match the category.
func FilterByCategory(expenses []Expense, category Category) []Expense {
	// TODO
	return nil
}

// TotalByCategory returns the total amount spent per category.
func TotalByCategory(expenses []Expense) map[Category]float64 {
	// TODO
	return nil
}

// HighestExpense returns the most expensive expense.
// The bool is false when the slice is empty.
func HighestExpense(expenses []Expense) (Expense, bool) {
	// TODO
	return Expense{}, false
}

// RemoveExpense returns a NEW slice without the expense with the given ID.
// The bool reports whether an expense was actually removed.
func RemoveExpense(expenses []Expense, id int) ([]Expense, bool) {
	// TODO
	return nil, false
}

// FormatExpense renders an expense as a single human-readable line.
func FormatExpense(e Expense) string {
	// TODO
	return ""
}

func main() {
	fmt.Println("Expense Tracker")
	// TODO (bonus): once all tests pass, build a few expenses here
	// and print a summary using the functions above.
}