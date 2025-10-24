package spentenergy

import (
	"time"

	"github.com/Yandex-Practicum/tracker/internal/errorsx"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, errorsx.ErrNegativeSteps
	}
	if weight <= 0 {
		return 0.0, errorsx.ErrNegativeWeight
	}
	if height <= 0 {
		return 0.0, errorsx.ErrNegativeHeight
	}
	if duration <= 0 {
		return 0.0, errorsx.ErrNegativeDuration
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	return ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, errorsx.ErrNegativeSteps
	}
	if weight <= 0 {
		return 0.0, errorsx.ErrNegativeWeight
	}
	if height <= 0 {
		return 0.0, errorsx.ErrNegativeHeight
	}
	if duration <= 0 {
		return 0.0, errorsx.ErrNegativeDuration
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	return (weight * meanSpeed * duration.Minutes()) / minInH, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0.0
	}
	distance := Distance(steps, height)
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return (float64(steps) * height * stepLengthCoefficient) / mInKm
}
