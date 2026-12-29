package examples

import (
	"io"
	"unsafe"
)

type returnPointer = *int
type returnAddress uintptr

type returnError struct{}

func (*returnError) Error() string { return "" }

type returnMapError map[string]int

func (returnMapError) Error() string { return "" }

type returnSliceError []int

func (returnSliceError) Error() string { return "" }

type returnBytesError []byte

func (returnBytesError) Error() string { return "" }

type returnValueError struct{}

func (returnValueError) Error() string { return "" }

func typedNil() (*int, error) {
	return returnPointer(nil), error(nil) // want "return both a `nil` error and an invalid value"
}

func parenthesizedNil() (*int, error) {
	return (nil), (nil) // want "return both a `nil` error and an invalid value"
}

func convertedInterfaceNil() (any, error) {
	return any(error(nil)), error(nil) // want "return both a `nil` error and an invalid value"
}

func implicitlyBoxedNilValue() (any, error) {
	return (*int)(nil), nil
}

func explicitlyBoxedNilValue() (any, error) {
	return any((*int)(nil)), nil
}

func implicitlyBoxedNilError() (*int, error) {
	return nil, (*returnError)(nil)
}

func explicitlyBoxedNilError() (*int, error) {
	return nil, error((*returnError)(nil))
}

func typedZero() (returnAddress, error) {
	const zero = 1 - 1
	return returnAddress(zero), error(nil) // want "return both a `nil` error and an invalid value"
}

func parenthesizedZero() (uintptr, error) {
	return (0), nil // want "return both a `nil` error and an invalid value"
}

func constantZero() (uintptr, error) {
	const zero uintptr = 0
	return zero, nil // want "return both a `nil` error and an invalid value"
}

func unsafeTypedNil() (unsafe.Pointer, error) {
	return unsafe.Pointer((*int)(nil)), nil // want "return both a `nil` error and an invalid value"
}

func concretePointerError() (*int, *returnError) {
	return nil, (*returnError)(nil) // want "return both a `nil` error and an invalid value"
}

func concreteMapError() (*int, returnMapError) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func concreteSliceError() (*int, returnSliceError) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func convertedEmptySliceError() (*int, returnBytesError) {
	return nil, returnBytesError(string([]byte(nil)))
}

func concreteValueError() (*int, returnValueError) {
	return nil, returnValueError{}
}

func genericPointer[T ~*int]() (T, error) {
	return T(nil), nil // want "return both a `nil` error and an invalid value"
}

func genericMixed[T ~*int | ~map[string]int]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func genericMixedWithSlice[T ~*int | ~[]int]() (T, error) {
	return nil, nil
}

type pointerOrSlice interface{ ~*int | ~[]int }

func genericIntersection[T interface {
	pointerOrSlice
	comparable
}]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

type returnPointerOrMap interface{ ~*int | ~map[string]int }

func genericEmbeddedUnion[T returnPointerOrMap | ~chan int]() (T, error) {
	return nil, nil // want "return both a `nil` error and an invalid value"
}

func genericUnboundedUnion[T returnPointerOrMap | any](v T) (T, error) {
	return v, nil
}

func genericAddress[T ~uintptr]() (T, error) {
	return T(0), nil // want "return both a `nil` error and an invalid value"
}

func genericConvertedAddress[T ~uintptr]() (uintptr, error) {
	return uintptr(T(0)), nil // want "return both a `nil` error and an invalid value"
}

func genericUnrestricted[T any](value T) (T, error) {
	return value, io.EOF
}

func genericError[T interface {
	*returnError
	error
}]() (*int, T) {
	return nil, T(nil) // want "return both a `nil` error and an invalid value"
}

func genericBoxedError[T interface {
	*returnError
	error
}]() (*int, error) {
	return nil, T(nil)
}
