package examples

import "io"

func groupedResults() (first, second *int, err error) {
	return nil, nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func oneInvalidGroupedResult() (first, second *int, err error) {
	return new(int), nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func validGroupedResults() (first, second *int, err error) {
	return new(int), new(int), nil
}

func groupedErrors() (value *int, firstErr, finalErr error) {
	return nil, io.EOF, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
}

func nonNilFinalError() (value *int, firstErr, finalErr error) {
	return nil, nil, io.EOF
}

func errorInMiddle() (*int, error, int) {
	return nil, nil, 1
}

func groupedCallback() func() (first, second *int, err error) {
	return func() (first, second *int, err error) {
		return nil, nil, nil // want "return both a `nil` error and an invalid value: use a sentinel error instead"
	}
}

func groupedBareReturn() (first, second *int, err error) {
	return
}

func forwardedGroupedReturn() (first, second *int, err error) {
	return groupedResults()
}
