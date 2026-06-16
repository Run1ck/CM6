package ode

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Equation struct {
	Key   string
	Label string
	F     func(x, y float64) float64
	Exact func(x0, y0, x float64) float64
}

type Row struct {
	I      int     `json:"i"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	YExact float64 `json:"y_exact"`
	Error  float64 `json:"error"`
}
