package web

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

func ParseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	if s == "" {
		return 0, errors.New("пустое значение")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errors.New("значение должно быть конечным числом")
	}
	return v, nil
}
