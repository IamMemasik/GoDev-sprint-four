package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func FormatDuration(duration time.Duration) string {
	/* 	h := int(duration.Hours())
	   	m := int(duration.Minutes()) % minInH
	   	return fmt.Sprintf("%d.%02d ч.", h, m) */
	return fmt.Sprintf("%.2f ч.", duration.Hours())

}

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных: %s", data)
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверный формат количества шагов: %s", dataSlice[0])
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("шаги не пройдены: %d", steps)
	}

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверный формат времени %q: %w", dataSlice[2], err)
	}
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("время не прошло: %s", dataSlice[2])
	}

	return steps, dataSlice[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch activityType {
	case "Ходьба", "ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %s\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activityType, FormatDuration(duration), distance(steps, height), meanSpeed(steps, height, duration), calories), nil

	case "Бег", "бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %s\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activityType, FormatDuration(duration), distance(steps, height), meanSpeed(steps, height, duration), calories), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activityType)
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 || steps <= 0 || weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("неверные входные данные: шаги=%d, вес=%.2f, рост=%.2f, время=%s", steps, weight, height, duration)
	}
	averageSpeed := meanSpeed(steps, height, duration)
	return (weight * averageSpeed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 || steps <= 0 || weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("неверные входные данные: шаги=%d, вес=%.2f, рост=%.2f, время=%s", steps, weight, height, duration)
	}
	averageSpeed := meanSpeed(steps, height, duration)
	return (weight * averageSpeed * duration.Minutes() / minInH * walkingCaloriesCoefficient), nil
}
