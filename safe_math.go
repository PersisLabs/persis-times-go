package persistimes

import "math"

type safeMath struct{}

// SafeMath: fungsi matematika yang tidak menghasilkan NaN/±Inf (port SafeMath Dart).
var SafeMath safeMath

// Sqrt: 0 untuk nilai negatif atau tidak berhingga.
func (safeMath) Sqrt(value float64) float64 {
	if value < 0 || !isFinite(value) {
		return 0.0
	}
	return math.Sqrt(value)
}

// Asin dengan argumen dijepit ke [-1, 1]; 0 bila tidak berhingga.
func (safeMath) Asin(value float64) float64 {
	if !isFinite(value) {
		return 0.0
	}
	if value > 1.0 {
		value = 1.0
	}
	if value < -1.0 {
		value = -1.0
	}
	return math.Asin(value)
}

// Acos dengan argumen dijepit ke [-1, 1]; 0 bila tidak berhingga.
func (safeMath) Acos(value float64) float64 {
	if !isFinite(value) {
		return 0.0
	}
	if value > 1.0 {
		value = 1.0
	}
	if value < -1.0 {
		value = -1.0
	}
	return math.Acos(value)
}

// SafeDiv: a / b, atau fallback bila input/hasil tidak berhingga atau b = 0 (Dart: fallback default 0.0).
func (safeMath) SafeDiv(a, b, fallback float64) float64 {
	if !isFinite(a) || !isFinite(b) || b == 0 {
		return fallback
	}
	result := a / b
	if isFinite(result) {
		return result
	}
	return fallback
}

// Clamp: min bila tidak berhingga.
func (safeMath) Clamp(value, min, max float64) float64 {
	if !isFinite(value) {
		return min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// IsValid: bukan nil dan berhingga.
func (safeMath) IsValid(value *float64) bool {
	return isFiniteNum(value)
}
