package ode

import "math"

func buildGrid(x0, xn, h float64) []float64 {
	n := int(math.Round((xn - x0) / h))
	if n < 1 {
		n = 1
	}
	xs := make([]float64, n+1)
	for i := 0; i <= n; i++ {
		xs[i] = x0 + float64(i)*h
	}
	xs[n] = xn
	return xs
}

func makeRows(xs, ys []float64, exact func(x float64) float64) []Row {
	rows := make([]Row, len(xs))
	for i := range xs {
		ye := exact(xs[i])
		rows[i] = Row{
			I:      i,
			X:      xs[i],
			Y:      ys[i],
			YExact: ye,
			Error:  math.Abs(ye - ys[i]),
		}
	}
	return rows
}
