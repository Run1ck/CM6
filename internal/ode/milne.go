package ode

import (
	"errors"
	"math"
)

const milneMaxIter = 100

func Milne(
	f func(x, y float64) float64,
	x0, y0, xn, h, eps float64,
	exact func(x float64) float64,
) ([]Row, error) {
	xs := buildGrid(x0, xn, h)
	n := len(xs) - 1
	if n < 3 {
		return nil, errors.New("для метода Милна требуется минимум 4 узла — уменьшите шаг h")
	}

	ys := make([]float64, len(xs))
	ys[0] = y0
	for i := 0; i < 3; i++ {
		ys[i+1] = rk4Step(f, xs[i], ys[i], xs[i+1]-xs[i])
	}

	fv := make([]float64, len(xs))
	for i := 0; i <= 3; i++ {
		fv[i] = f(xs[i], ys[i])
	}

	for i := 3; i < n; i++ {
		pred := ys[i-3] + (4*h/3)*(2*fv[i-2]-fv[i-1]+2*fv[i])
		corr := pred
		for iter := 0; iter < milneMaxIter; iter++ {
			fNext := f(xs[i+1], corr)
			next := ys[i-1] + (h/3)*(fv[i-1]+4*fv[i]+fNext)
			done := math.Abs(next-corr) < eps
			corr = next
			if done {
				break
			}
		}
		ys[i+1] = corr
		fv[i+1] = f(xs[i+1], corr)
	}

	return makeRows(xs, ys, exact), nil
}
