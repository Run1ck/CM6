package ode

func eulerValues(f func(x, y float64) float64, xs []float64, y0 float64) []float64 {
	ys := make([]float64, len(xs))
	ys[0] = y0
	for i := 0; i+1 < len(xs); i++ {
		h := xs[i+1] - xs[i]
		ys[i+1] = ys[i] + h*f(xs[i], ys[i])
	}
	return ys
}

func Euler(f func(x, y float64) float64, x0, y0, xn, h float64, exact func(x float64) float64) []Row {
	xs := buildGrid(x0, xn, h)
	ys := eulerValues(f, xs, y0)
	return makeRows(xs, ys, exact)
}
