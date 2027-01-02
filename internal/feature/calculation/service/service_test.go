package service

import (
	"errors"
	"math"
	"testing"

	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
)

func TestNewCalculation(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name    string
		a, b    float64
		op      domain.Operation
		want    float64
		wantErr error
	}{
		{"addition", 0, 3, "+", 3, nil},
		{"subtraction", 3, 5, "-", -2, nil},
		{"multiplication", -3, 1.5, "*", -4.5, nil},
		{"division", 7, 2, "/", 3.5, nil},
		{"zero divisor", 1, 0, "/", 0, domain.ErrDivisionByZero},
		{"unknown operation", 1, 2, "%", 0, domain.ErrInvalidOperation},
		{"not a number", math.NaN(), 1, "-", 0, domain.ErrInvalidNumber},
		{"infinity", 0, math.Inf(1), "+", 0, domain.ErrInvalidNumber},
		{"overflow", math.MaxFloat64, 2, "*", 0, domain.ErrInvalidNumber},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newCalculation(domain.Input{A: tt.a, B: tt.b, Operation: tt.op})
			if !errors.Is(err, tt.wantErr) || got.Result != tt.want {
				t.Errorf("got (%v, %v), want (%v, %v)", got.Result, err, tt.want, tt.wantErr)
			}
		})
	}
}
