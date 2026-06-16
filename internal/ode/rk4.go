package ode

func rk4Step(f func(x, y float64) float64, x, y, h float64) float64 {
	k1 := f(x, y)
	k2 := f(x+h/2, y+h/2*k1)
	k3 := f(x+h/2, y+h/2*k2)
	k4 := f(x+h, y+h*k3)
	return y + h/6*(k1+2*k2+2*k3+k4)
}

func rk4Values(f func(x, y float64) float64, xs []float64, y0 float64) []float64 {
	ys := make([]float64, len(xs))
	ys[0] = y0
	for i := 0; i+1 < len(xs); i++ {
		h := xs[i+1] - xs[i]
		ys[i+1] = rk4Step(f, xs[i], ys[i], h)
	}
	return ys
}

func RungeKutta4(f func(x, y float64) float64, x0, y0, xn, h float64, exact func(x float64) float64) []Row {
	xs := buildGrid(x0, xn, h)
	ys := rk4Values(f, xs, y0)
	return makeRows(xs, ys, exact)
}
