package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"lab6/internal/ode"
)

//go:embed templates/* static/*
var assets embed.FS

type methodKey string

const (
	methodEuler methodKey = "euler"
	methodRK4   methodKey = "rk4"
	methodMilne methodKey = "milne"
)

const (
	maxSteps    = 100000
	plotSamples = 400
	defaultEps  = 1e-6
)

type solveRequest struct {
	Equation string   `json:"equation"`
	X0       string   `json:"x0"`
	Y0       string   `json:"y0"`
	Xn       string   `json:"xn"`
	H        string   `json:"h"`
	Eps      string   `json:"eps"`
	Methods  []string `json:"methods"`
}

type accuracy struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
	Order int     `json:"order,omitempty"`
}

type methodResult struct {
	Method   string    `json:"method"`
	Key      string    `json:"key"`
	Kind     string    `json:"kind"`
	Rows     []ode.Row `json:"rows"`
	Accuracy accuracy  `json:"accuracy"`
	Valid    bool      `json:"valid"`
	Error    string    `json:"error,omitempty"`
}

type plotCurve struct {
	Name   string      `json:"name"`
	Points []ode.Point `json:"points"`
}

type solveResponse struct {
	Equation   string         `json:"equation"`
	X0         float64        `json:"x0"`
	Y0         float64        `json:"y0"`
	Xn         float64        `json:"xn"`
	H          float64        `json:"h"`
	Eps        float64        `json:"eps"`
	N          int            `json:"n"`
	Results    []methodResult `json:"results"`
	ExactCurve []ode.Point    `json:"exact_curve"`
	PlotCurves []plotCurve    `json:"plot_curves"`
	Warning    string         `json:"warning,omitempty"`
	Error      string         `json:"error,omitempty"`
}

func RegisterRoutes(r chi.Router) {
	tplFS, err := fs.Sub(assets, "templates")
	if err != nil {
		panic(err)
	}
	tpl := template.Must(template.ParseFS(tplFS, "*.html"))

	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tpl.ExecuteTemplate(w, "index.html", nil); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	r.Get("/api/equations", handleEquations)
	r.Post("/api/solve", handleSolve)
}

func writeJSONError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(solveResponse{Error: msg})
}

func handleEquations(w http.ResponseWriter, _ *http.Request) {
	type eqInfo struct {
		Key   string `json:"key"`
		Label string `json:"label"`
	}
	var list []eqInfo
	for _, eq := range ode.Equations() {
		list = append(list, eqInfo{Key: eq.Key, Label: eq.Label})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(list)
}

func handleSolve(w http.ResponseWriter, req *http.Request) {
	var in solveRequest
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		writeJSONError(w, "Не удалось разобрать JSON запроса: "+err.Error())
		return
	}

	eq, ok := ode.EquationByKey(in.Equation)
	if !ok {
		writeJSONError(w, "Неизвестное уравнение: "+in.Equation)
		return
	}

	x0, err := ParseFloat(in.X0)
	if err != nil {
		writeJSONError(w, "Некорректное значение x₀: "+err.Error())
		return
	}
	y0, err := ParseFloat(in.Y0)
	if err != nil {
		writeJSONError(w, "Некорректное значение y₀: "+err.Error())
		return
	}
	xn, err := ParseFloat(in.Xn)
	if err != nil {
		writeJSONError(w, "Некорректное значение xₙ: "+err.Error())
		return
	}
	h, err := ParseFloat(in.H)
	if err != nil {
		writeJSONError(w, "Некорректное значение шага h: "+err.Error())
		return
	}

	if xn <= x0 {
		writeJSONError(w, "Правая граница xₙ должна быть больше левой x₀.")
		return
	}
	if h <= 0 {
		writeJSONError(w, "Шаг h должен быть положительным.")
		return
	}
	if (xn-x0)/h > maxSteps {
		writeJSONError(w, fmt.Sprintf("Слишком много шагов (> %d) — увеличьте шаг h.", maxSteps))
		return
	}

	eps := defaultEps
	if strings.TrimSpace(in.Eps) != "" {
		if v, err := ParseFloat(in.Eps); err == nil && v > 0 {
			eps = v
		}
	}

	exact := func(x float64) float64 { return eq.Exact(x0, y0, x) }

	resp := solveResponse{
		Equation: eq.Label,
		X0:       x0,
		Y0:       y0,
		Xn:       xn,
		H:        h,
		Eps:      eps,
		N:        int(math.Round((xn - x0) / h)),
	}

	requested := in.Methods
	if len(requested) == 0 {
		requested = []string{string(methodEuler), string(methodRK4), string(methodMilne)}
	}

	for _, k := range requested {
		key := methodKey(strings.TrimSpace(k))
		res := computeMethod(key, eq, x0, y0, xn, h, eps, exact)
		if res != nil {
			sanitizeResult(res)
			resp.Results = append(resp.Results, *res)
		}
	}

	resp.ExactCurve = sampleExact(exact, x0, xn, plotSamples)
	for _, res := range resp.Results {
		if !res.Valid {
			continue
		}
		pts := make([]ode.Point, len(res.Rows))
		for i, r := range res.Rows {
			pts[i] = ode.Point{X: r.X, Y: r.Y}
		}
		resp.PlotCurves = append(resp.PlotCurves, plotCurve{Name: res.Method, Points: pts})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}

func computeMethod(
	key methodKey, eq ode.Equation,
	x0, y0, xn, h, eps float64,
	exact func(x float64) float64,
) *methodResult {
	switch key {
	case methodEuler:
		rows := ode.Euler(eq.F, x0, y0, xn, h, exact)
		return &methodResult{
			Method: "Метод Эйлера",
			Key:    string(methodEuler),
			Kind:   "Одношаговый",
			Rows:   rows,
			Valid:  true,
			Accuracy: accuracy{
				Type:  "runge",
				Order: 1,
				Value: ode.EulerRunge(eq.F, x0, y0, xn, h),
			},
		}

	case methodRK4:
		rows := ode.RungeKutta4(eq.F, x0, y0, xn, h, exact)
		return &methodResult{
			Method: "Метод Рунге-Кутты 4-го порядка",
			Key:    string(methodRK4),
			Kind:   "Одношаговый",
			Rows:   rows,
			Valid:  true,
			Accuracy: accuracy{
				Type:  "runge",
				Order: 4,
				Value: ode.RK4Runge(eq.F, x0, y0, xn, h),
			},
		}

	case methodMilne:
		rows, err := ode.Milne(eq.F, x0, y0, xn, h, eps, exact)
		if err != nil {
			return &methodResult{
				Method: "Метод Милна",
				Key:    string(methodMilne),
				Kind:   "Многошаговый",
				Valid:  false,
				Error:  err.Error(),
			}
		}
		return &methodResult{
			Method: "Метод Милна",
			Key:    string(methodMilne),
			Kind:   "Многошаговый",
			Rows:   rows,
			Valid:  true,
			Accuracy: accuracy{
				Type:  "exact",
				Value: maxError(rows),
			},
		}
	}
	return nil
}

func sanitizeResult(res *methodResult) {
	if !res.Valid {
		return
	}
	ok := isFinite(res.Accuracy.Value)
	for _, r := range res.Rows {
		if !isFinite(r.Y) || !isFinite(r.YExact) || !isFinite(r.Error) {
			ok = false
			break
		}
	}
	if !ok {
		res.Valid = false
		res.Rows = nil
		res.Accuracy = accuracy{}
		res.Error = "решение выходит за пределы машинного диапазона чисел — уменьшите интервал [x₀, xₙ]"
	}
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func maxError(rows []ode.Row) float64 {
	var m float64
	for _, r := range rows {
		if r.Error > m {
			m = r.Error
		}
	}
	return m
}

func sampleExact(exact func(x float64) float64, a, b float64, n int) []ode.Point {
	pts := make([]ode.Point, 0, n)
	if n < 2 {
		n = 2
	}
	step := (b - a) / float64(n-1)
	for i := 0; i < n; i++ {
		x := a + float64(i)*step
		y := exact(x)
		if math.IsNaN(y) || math.IsInf(y, 0) {
			continue
		}
		pts = append(pts, ode.Point{X: x, Y: y})
	}
	return pts
}
