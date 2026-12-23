package examples

func genericPointer[T ~*int]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func genericPointerUnion[T ~*int | ~*string]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func genericPointerOrMap[T ~*int | ~map[string]int]() (T, error) {
	return nil, nil
}

func genericIntersection[T interface {
	~*int | ~map[string]int
	~*int | ~[]int
}]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func genericAddress[T ~uintptr]() (T, error) {
	return 0, nil // want "return both a `nil` error and an invalid value"
}
