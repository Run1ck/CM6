package ode

import "math"

var equations = []Equation{
	{
		Key:   "exp",
		Label: "y' = y",
		F:     func(_, y float64) float64 { return y },
		Exact: func(x0, y0, x float64) float64 { return y0 * math.Exp(x-x0) },
	},
	{
		Key:   "linear",
		Label: "y' = x + y",
		F:     func(x, y float64) float64 { return x + y },
		Exact: func(x0, y0, x float64) float64 {
			return (y0+x0+1)*math.Exp(x-x0) - x - 1
		},
	},
	{
		Key:   "riccati",
		Label: "y' = y - x² + 1",
		F:     func(x, y float64) float64 { return y - x*x + 1 },
		Exact: func(x0, y0, x float64) float64 {
			c := y0 - (x0+1)*(x0+1)
			return (x+1)*(x+1) + c*math.Exp(x-x0)
		},
	},
	{
		Key:   "gauss",
		Label: "y' = -2·x·y",
		F:     func(x, y float64) float64 { return -2 * x * y },
		Exact: func(x0, y0, x float64) float64 {
			return y0 * math.Exp(x0*x0-x*x)
		},
	},
}

func Equations() []Equation { return equations }

func EquationByKey(key string) (Equation, bool) {
	for _, eq := range equations {
		if eq.Key == key {
			return eq, true
		}
	}
	return Equation{}, false
}
