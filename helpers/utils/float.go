package utils

import (
	"github.com/shopspring/decimal"
)

func AddFloat(val float64, params ...float64) float64 {
	for _, param := range params {
		val, _ = decimal.NewFromFloat(val).Add(decimal.NewFromFloat(param)).Float64()
	}
	return val
}

func SubFloat(val float64, params ...float64) float64 {
	for _, param := range params {
		val, _ = decimal.NewFromFloat(val).Sub(decimal.NewFromFloat(param)).Float64()
	}
	return val
}

func MulFloat(val float64, params ...float64) float64 {
	for _, param := range params {
		val, _ = decimal.NewFromFloat(val).Mul(decimal.NewFromFloat(param)).Float64()
	}
	return val
}

func DivFloat(val float64, params ...float64) float64 {
	for _, param := range params {
		val, _ = decimal.NewFromFloat(val).Div(decimal.NewFromFloat(param)).Float64()
	}
	return val
}
