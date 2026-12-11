package cloud

// NewDecimalForTest builds a fixed-point Decimal for external contract tests.
func NewDecimalForTest[T Precision](value int64) Decimal[T] {
	return Decimal[T]{p: *new(T), v: value}
}
