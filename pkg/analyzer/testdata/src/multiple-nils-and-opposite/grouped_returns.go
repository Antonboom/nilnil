package examples

import "io"

func groupedOpposite() (first, second *int, err error) {
	return new(int), new(int), io.EOF // want "return both a non-nil error and a valid value: use separate returns instead"
}

func validGroupedError() (first, second *int, err error) {
	return nil, nil, io.EOF
}

// Checking the outer return must not prune the inner function literal.
func oppositeWithCallback() (func() (*int, error), error) {
	return func() (*int, error) { // want "return both a non-nil error and a valid value: use separate returns instead"
		return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
	}, io.EOF
}
