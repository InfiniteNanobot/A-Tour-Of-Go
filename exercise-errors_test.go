package main

import (
    "errors"
    "math"
    "testing"
)

func TestSqrt(t *testing.T) {
    got, err := Sqrt(5)
    if err != nil {
        t.Fatalf("Sqrt(5) returned an unexpected error: %v", err)
    }
    if want := math.Sqrt(5); math.Abs(got-want) > 1e-10 {
        t.Errorf("Sqrt(5) = %v, want approximately %v", got, want)
    }

    _, err = Sqrt(-5)
    var sqrtErr ErrNegativeSquareRoot
    if !errors.As(err, &sqrtErr) {
        t.Errorf("Sqrt(-5) error = %v, want ErrNegativeSquareRoot", err)
    }
}
