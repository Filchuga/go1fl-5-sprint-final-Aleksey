package spentenergy

import (
	"fmt"
	"time"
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
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, fmt.Errorf("Входные параметры должны быть больше 0\nУ вас: шаги %d, вес %.2f кг, рост %.2f м, время активности %v\n", steps, weight, height, duration)
	}
	minute := duration.Minutes()
	meanSpeed := MeanSpeed(steps, height, duration)
	caloriesM := weight * meanSpeed * minute
	caloriesH := caloriesM / minInH
	caloriesW := caloriesH * walkingCaloriesCoefficient
	return caloriesW, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, fmt.Errorf("Входные параметры должны быть больше 0\nУ вас: шаги %d, вес %.2f кг, рост %.2f м, время активности %v\n", steps, weight, height, duration)
	}
	minute := duration.Minutes()
	meanSpeed := MeanSpeed(steps, height, duration)
	caloriesM := weight * meanSpeed * minute
	caloriesH := caloriesM / minInH
	return caloriesH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0.0
	}
	distKm := Distance(steps, height)
	hour := duration.Hours()
	meanSpeed := distKm / hour
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
		return 0.0
	}
	stepsLeng := height * stepLengthCoefficient
	distM := float64(steps) * stepsLeng
	distKm := distM / mInKm
	return distKm
}
