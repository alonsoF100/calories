package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	chunked := strings.Split(data, ",")
	if l := len(chunked); l != 2 {
		return 0, 0, fmt.Errorf("expected slice length: 2, actual slice length: %d", l)
	}

	steps, err := strconv.Atoi(chunked[0])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get a int from a string = %s: %w", chunked[0], err)
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	duration, err := time.ParseDuration(chunked[1])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get a time.Duration from a string = %s: %w", chunked[1], err)
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("Parsing error: %v", err)
		return ""
	}

	if steps <= 0 {
		log.Printf("Number of steps must be positive: %d", steps)
		return ""
	}

	distanceKm := stepLength * float64(steps) / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("Failed to calculate walking calories: %v", err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", distanceKm) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)
	return result
}
