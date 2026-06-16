package ode

import "math"

func rungeError(
	values func(xs []float64, y0 float64) []float64,
	x0, y0, xn, h float64, p int,
) float64 {
	xsH := buildGrid(x0, xn, h)
	xsHalf := buildGrid(x0, xn, h/2)
	yH := values(xsH, y0)
	yHalf := values(xsHalf, y0)

	denom := math.Pow(2, float64(p)) - 1
	var maxErr float64
	for i := range xsH {
		j := 2 * i
		if j >= len(yHalf) {
			break
		}
		d := math.Abs(yHalf[j]-yH[i]) / denom
		if d > maxErr {
			maxErr = d
		}
	}
	return maxErr
}

func EulerRunge(f func(x, y float64) float64, x0, y0, xn, h float64) float64 {
	return rungeError(func(xs []float64, y0 float64) []float64 {
		return eulerValues(f, xs, y0)
	}, x0, y0, xn, h, 1)
}

func RK4Runge(f func(x, y float64) float64, x0, y0, xn, h float64) float64 {
	return rungeError(func(xs []float64, y0 float64) []float64 {
		return rk4Values(f, xs, y0)
	}, x0, y0, xn, h, 4)
}
