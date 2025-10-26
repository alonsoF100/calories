package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	//Не понадобилась константа, тк длинна шаша считалась по формуле height * stepLengthCoefficient
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	chunked := strings.Split(data, ",")
	if l := len(chunked); l != 3 {
		return 0, "", 0, fmt.Errorf("expected slice length: 3, actual slice length: %d", l)
	}

	steps, err := strconv.Atoi(chunked[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("failed to get a int from a string = %s: %w", chunked[0], err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	duration, err := time.ParseDuration(chunked[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("failed to get a time.Duration from a string = %s: %w", chunked[2], err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	return steps, chunked[1], duration, nil
}

func distance(steps int, height float64) float64 {
	distanceKm := height * stepLengthCoefficient * float64(steps) / mInKm

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := distance(steps, height)
	hours := duration.Hours()

	return distance / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		return "", fmt.Errorf("failed to parse data: %s: %w", data, err)
	}

	var calories float64
	switch trainingType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate calories with RunningSpentCalories: %w", err)
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate calories with WalkingSpentCalories: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", trainingType)
	}

	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	result := fmt.Sprintf("Тип тренировки: %s\n", trainingType) +
		fmt.Sprintf("Длительность: %.2f ч.\n", duration.Hours()) +
		fmt.Sprintf("Дистанция: %.2f км.\n", distance) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", calories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weigth must be positive, got: %.2f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got: %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weigth must be positive, got: %.2f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got: %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient, nil
}
