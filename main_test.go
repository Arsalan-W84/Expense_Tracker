package main

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// approxEqual compares floats with a small tolerance, because
// floating point arithmetic is not always exact (e.g. 0.1 + 0.2).
func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

// sampleExpenses returns a fresh slice for each test, so tests can't
// accidentally affect each other.
func sampleExpenses() []Expense {
	return []Expense{
		{ID: 1, Description: "Lunch", Amount: 12.50, Category: Food},
		{ID: 2, Description: "Bus pass", Amount: 45.00, Category: Transport},
		{ID: 3, Description: "Groceries", Amount: 80.00, Category: Food},
		{ID: 4, Description: "Electricity", Amount: 120.00, Category: Bills},
		{ID: 5, Description: "Cinema", Amount: 15.00, Category: Entertainment},
	}
}

// ---------------------------------------------------------------------------
// IsValidCategory
// ---------------------------------------------------------------------------

func TestIsValidCategory(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		want     bool
	}{
		{"food", Food, true},
		{"transport", Transport, true},
		{"entertainment", Entertainment, true},
		{"bills", Bills, true},
		{"unknown", Category("pets"), false},
		{"empty", Category(""), false},
		{"wrong case", Category("Food"), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidCategory(tc.category); got != tc.want {
				t.Errorf("IsValidCategory(%q) = %v, want %v", tc.category, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// NewExpense
// ---------------------------------------------------------------------------

func TestNewExpense_Valid(t *testing.T) {
	got, err := NewExpense(7, "Coffee", 3.50, Food)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := Expense{ID: 7, Description: "Coffee", Amount: 3.50, Category: Food}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewExpense_Errors(t *testing.T) {
	tests := []struct {
		name        string
		description string
		amount      float64
		category    Category
		wantErr     error
	}{
		{"empty description", "", 10, Food, ErrEmptyDescription},
		{"zero amount", "Coffee", 0, Food, ErrInvalidAmount},
		{"negative amount", "Coffee", -5, Food, ErrInvalidAmount},
		{"unknown category", "Coffee", 10, Category("pets"), ErrInvalidCategory},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewExpense(1, tc.description, tc.amount, tc.category)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got error %v, want %v", err, tc.wantErr)
			}
			if got != (Expense{}) {
				t.Errorf("on error, expected zero-value Expense, got %+v", got)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Classify
// ---------------------------------------------------------------------------

func TestClassify(t *testing.T) {
	tests := []struct {
		amount float64
		want   string
	}{
		{0.01, "small"},
		{19.99, "small"},
		{20, "medium"},
		{50, "medium"},
		{99.99, "medium"},
		{100, "large"},
		{5000, "large"},
	}

	for _, tc := range tests {
		if got := Classify(tc.amount); got != tc.want {
			t.Errorf("Classify(%v) = %q, want %q", tc.amount, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// TotalSpent
// ---------------------------------------------------------------------------

func TestTotalSpent(t *testing.T) {
	t.Run("multiple expenses", func(t *testing.T) {
		if got := TotalSpent(sampleExpenses()); !approxEqual(got, 272.50) {
			t.Errorf("got %v, want 272.50", got)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		if got := TotalSpent([]Expense{}); got != 0 {
			t.Errorf("got %v, want 0", got)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		if got := TotalSpent(nil); got != 0 {
			t.Errorf("got %v, want 0", got)
		}
	})
}

// ---------------------------------------------------------------------------
// Average (variadic function)
// ---------------------------------------------------------------------------

func TestAverage(t *testing.T) {
	t.Run("several values", func(t *testing.T) {
		if got := Average(10, 20, 30); !approxEqual(got, 20) {
			t.Errorf("got %v, want 20", got)
		}
	})

	t.Run("single value", func(t *testing.T) {
		if got := Average(7.5); !approxEqual(got, 7.5) {
			t.Errorf("got %v, want 7.5", got)
		}
	})

	t.Run("no values returns 0 (not NaN)", func(t *testing.T) {
		if got := Average(); got != 0 {
			t.Errorf("got %v, want 0", got)
		}
	})

	t.Run("works with a spread slice", func(t *testing.T) {
		amounts := []float64{1, 2, 3, 4}
		if got := Average(amounts...); !approxEqual(got, 2.5) {
			t.Errorf("got %v, want 2.5", got)
		}
	})
}

// ---------------------------------------------------------------------------
// FilterByCategory
// ---------------------------------------------------------------------------

func TestFilterByCategory(t *testing.T) {
	t.Run("matches are returned in original order", func(t *testing.T) {
		got := FilterByCategory(sampleExpenses(), Food)
		want := []Expense{
			{ID: 1, Description: "Lunch", Amount: 12.50, Category: Food},
			{ID: 3, Description: "Groceries", Amount: 80.00, Category: Food},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("no matches gives an empty result", func(t *testing.T) {
		list := []Expense{{ID: 1, Description: "Lunch", Amount: 12.50, Category: Food}}
		if got := FilterByCategory(list, Bills); len(got) != 0 {
			t.Errorf("expected no results, got %+v", got)
		}
	})

	t.Run("does not modify the input", func(t *testing.T) {
		input := sampleExpenses()
		FilterByCategory(input, Food)
		if !reflect.DeepEqual(input, sampleExpenses()) {
			t.Errorf("input slice was modified: %+v", input)
		}
	})
}

// ---------------------------------------------------------------------------
// TotalByCategory (maps)
// ---------------------------------------------------------------------------

func TestTotalByCategory(t *testing.T) {
	t.Run("sums per category", func(t *testing.T) {
		got := TotalByCategory(sampleExpenses())

		want := map[Category]float64{
			Food:          92.50,
			Transport:     45.00,
			Bills:         120.00,
			Entertainment: 15.00,
		}

		if len(got) != len(want) {
			t.Fatalf("got %d categories, want %d: %v", len(got), len(want), got)
		}
		for category, wantTotal := range want {
			if !approxEqual(got[category], wantTotal) {
				t.Errorf("total for %q = %v, want %v", category, got[category], wantTotal)
			}
		}
	})

	t.Run("only includes categories that appear", func(t *testing.T) {
		list := []Expense{{ID: 1, Description: "Lunch", Amount: 10, Category: Food}}
		got := TotalByCategory(list)

		if _, found := got[Bills]; found {
			t.Errorf("Bills should not be in the map: %v", got)
		}
		if len(got) != 1 {
			t.Errorf("expected exactly 1 entry, got %v", got)
		}
	})

	t.Run("empty input gives a usable, empty map", func(t *testing.T) {
		got := TotalByCategory(nil)
		if got == nil {
			t.Fatal("expected a non-nil map")
		}
		if len(got) != 0 {
			t.Errorf("expected empty map, got %v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// HighestExpense
// ---------------------------------------------------------------------------

func TestHighestExpense(t *testing.T) {
	t.Run("finds the highest", func(t *testing.T) {
		got, ok := HighestExpense(sampleExpenses())
		if !ok {
			t.Fatal("expected ok to be true")
		}
		if got.ID != 4 {
			t.Errorf("got expense ID %d, want 4 (Electricity)", got.ID)
		}
	})

	t.Run("first one wins on a tie", func(t *testing.T) {
		list := []Expense{
			{ID: 1, Description: "A", Amount: 50, Category: Food},
			{ID: 2, Description: "B", Amount: 50, Category: Bills},
		}
		got, ok := HighestExpense(list)
		if !ok || got.ID != 1 {
			t.Errorf("got (%+v, %v), want ID 1 and ok=true", got, ok)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		got, ok := HighestExpense([]Expense{})
		if ok {
			t.Error("expected ok to be false")
		}
		if got != (Expense{}) {
			t.Errorf("expected zero-value Expense, got %+v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// RemoveExpense
// ---------------------------------------------------------------------------

func TestRemoveExpense(t *testing.T) {
	t.Run("removes from the middle and keeps order", func(t *testing.T) {
		got, removed := RemoveExpense(sampleExpenses(), 3)
		if !removed {
			t.Fatal("expected removed to be true")
		}

		gotIDs := make([]int, 0, len(got))
		for _, e := range got {
			gotIDs = append(gotIDs, e.ID)
		}
		wantIDs := []int{1, 2, 4, 5}
		if !reflect.DeepEqual(gotIDs, wantIDs) {
			t.Errorf("remaining IDs = %v, want %v", gotIDs, wantIDs)
		}
	})

	t.Run("removes first and last", func(t *testing.T) {
		got, _ := RemoveExpense(sampleExpenses(), 1)
		if len(got) != 4 || got[0].ID != 2 {
			t.Errorf("removing first failed: %+v", got)
		}

		got, _ = RemoveExpense(sampleExpenses(), 5)
		if len(got) != 4 || got[len(got)-1].ID != 4 {
			t.Errorf("removing last failed: %+v", got)
		}
	})

	t.Run("unknown ID changes nothing", func(t *testing.T) {
		got, removed := RemoveExpense(sampleExpenses(), 999)
		if removed {
			t.Error("expected removed to be false")
		}
		if !reflect.DeepEqual(got, sampleExpenses()) {
			t.Errorf("expected the same expenses back, got %+v", got)
		}
	})

	t.Run("does not mutate the original slice", func(t *testing.T) {
		original := sampleExpenses()
		RemoveExpense(original, 2)
		if !reflect.DeepEqual(original, sampleExpenses()) {
			t.Errorf("original slice was modified: %+v", original)
		}
	})
}

// ---------------------------------------------------------------------------
// FormatExpense
// ---------------------------------------------------------------------------

func TestFormatExpense(t *testing.T) {
	tests := []struct {
		name string
		in   Expense
		want string
	}{
		{
			"decimal amount",
			Expense{ID: 1, Description: "Lunch", Amount: 12.5, Category: Food},
			"#1 Lunch $12.50 [food]",
		},
		{
			"whole amount is padded to 2 decimals",
			Expense{ID: 42, Description: "Electricity", Amount: 120, Category: Bills},
			"#42 Electricity $120.00 [bills]",
		},
		{
			"rounds to 2 decimals",
			Expense{ID: 3, Description: "Snack", Amount: 2.999, Category: Food},
			"#3 Snack $3.00 [food]",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatExpense(tc.in); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}