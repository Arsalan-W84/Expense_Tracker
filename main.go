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
	if c == Food || c == Entertainment || c== Transport || c== Bills  {
		return true
	}
	return false
}

// NewExpense validates its inputs and builds an Expense.
func NewExpense(id int, description string, amount float64, category Category) (Expense, error) {
	// TODO
	if description == "" {
		return Expense{} , ErrEmptyDescription 
	} else if amount <= 0.0 {
		return Expense{}, ErrInvalidAmount
	} else if !IsValidCategory(category) {
		return Expense{}, ErrInvalidCategory
	}
	valid_expense  := Expense{
			ID : id,
			Description:  description,
			Amount:  amount,
			Category: category,
	}
	
	return valid_expense,nil
}

// Classify labels an amount as "small", "medium" or "large".
func Classify(amount float64) string {
	// TODO
	if(amount < 20.0 ){
		return "small"
	}else if amount < 100.0 {
		return "medium"
	}else {
		return  "large"
	}
}

// TotalSpent returns the sum of all expense amounts.
func TotalSpent(expenses []Expense) float64 {
	var Total float64 
	for _,val := range expenses {
		Total += val.Amount
	}
	return Total
}

// Average returns the mean of the given amounts (0 if none are given).
func Average(amounts ...float64) float64 {
	if(len(amounts) == 0) {
		return 0.0
	}
	var Sum float64
	for _,val := range amounts {
		Sum += val
	}
	return Sum/float64(len(amounts))
}

// FilterByCategory returns only the expenses that match the category.
func FilterByCategory(expenses []Expense, category Category) []Expense {
	var filt_expense []Expense
	for _,x := range expenses {
		if x.Category == category {
			filt_expense = append(filt_expense, x)
		}
	}
	return filt_expense
}

// TotalByCategory returns the total amount spent per category.
func TotalByCategory(expenses []Expense) map[Category]float64 {
	// TODO
	mp:=  make(map[Category]float64)

	for _,x := range expenses {
		mp[x.Category] += x.Amount
	}
	return mp
}

// HighestExpense returns the most expensive expense.
// The bool is false when the slice is empty.
func HighestExpense(expenses []Expense) (Expense, bool) {
	// TODO
	if(len(expenses) == 0){
		return Expense{}, false
	}
	Highest_exp := expenses[0]
	for i:=1;i<len(expenses);i++ {
		exp := expenses[i]
		if(exp.Amount > Highest_exp.Amount) {
			Highest_exp = exp
		}
	}
	return Highest_exp , true
}

// RemoveExpense returns a NEW slice without the expense with the given ID.
// The bool reports whether an expense was actually removed.
func RemoveExpense(expenses []Expense, id int) ([]Expense, bool) {
	
	// TODO
	var NewExpenses []Expense
	removed := false
	for _, x := range expenses {
		if x.ID == id {
			removed = true

		}else {
			NewExpenses = append(NewExpenses, x)
		}
	}
	return NewExpenses, removed
}

// FormatExpense renders an expense as a single human-readable line.
func FormatExpense(e Expense) string {
	// TODO
	return fmt.Sprintf("#%d %s $%.2f [%v]" , e.ID,e.Description,e.Amount, e.Category)
}

func main() {
	fmt.Println("Expense Tracker")
	// TODO (bonus): once all tests pass, build a few expenses here
	// and print a summary using the functions above.
}