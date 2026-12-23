package examples

// The outer return has only one result. Its function literal must still be analyzed.
func returnedCallback() func() (*int, error) {
	return func() (*int, error) {
		return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
	}
}

func returnedValidCallback() func() (*int, error) {
	return func() (*int, error) {
		return new(int), nil
	}
}

// With only-two enabled, three results must be ignored, regardless of error position.
func errorInMiddle() (*int, error, int) {
	return nil, nil, 1
}

func severalErrors() (*int, error, error) {
	return nil, nil, nil
}

func groupedResults() (first, second *int, err error) {
	return nil, nil, nil
}

func pairedErrors() (first, last error) {
	return nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func namedBareReturn() (value *int, err error) {
	return
}

func forwardedReturn() (value *int, err error) {
	return namedBareReturn()
}
