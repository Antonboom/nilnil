package examples

import "io"

type typedError struct{}

func (*typedError) Error() string { return "" }

func typedNilOpposite() (*int, error) {
	return (*int)(nil), io.EOF
}

func typedErrorNilOpposite() (*int, error) {
	return new(int), error(nil)
}

func typedZeroOpposite() (uintptr, error) {
	return uintptr(0), io.EOF
}

func boxedNilErrorOpposite() (*int, error) {
	return new(int), (*typedError)(nil) // want "return both a non-nil error and a valid value"
}

func boxedNilValueOpposite() (any, error) {
	return any((*int)(nil)), io.EOF // want "return both a non-nil error and a valid value"
}

func concreteErrorOpposite() (*int, *typedError) {
	return new(int), new(typedError) // want "return both a non-nil error and a valid value"
}

func concreteNilErrorOpposite() (*int, *typedError) {
	return new(int), (*typedError)(nil)
}

type bytesError []byte

func (bytesError) Error() string { return "" }

func convertedEmptySliceErrorOpposite() (*int, bytesError) {
	return new(int), bytesError(string([]byte(nil))) // want "return both a non-nil error and a valid value"
}

func genericNonNil[T ~*int](v T) (T, error) {
	return v, io.EOF // want "return both a non-nil error and a valid value"
}

func genericSliceOrPointer[T ~*int | ~[]int](v T) (T, error) {
	return v, io.EOF
}

func genericAny[T any](v T) (T, error) {
	return v, io.EOF
}

func genericAddress[T ~uintptr]() (T, error) {
	if false {
		return T(0), io.EOF
	}
	return T(1), io.EOF // want "return both a non-nil error and a valid value"
}
