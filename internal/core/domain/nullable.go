package domain

// Nullable represents a field with three possible states.
//
//   - Set is false: the field was omitted.
//   - Set is true and Value is nil: the field was explicitly set to null.
//   - Set is true and Value is non-nil: the field was provided with a value.
type Nullable[T any] struct {
	Value *T
	Set   bool
}
