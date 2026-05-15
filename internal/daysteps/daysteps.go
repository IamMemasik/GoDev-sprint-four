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

	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: %s", data)
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат количества шагов: %s", dataSlice[0])
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("шаги не пройдены: %d", steps)
	}

	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат времени %q: %w", dataSlice[1], err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("время не верно: %s", dataSlice[1])
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return fmt.Sprintf("не удалось рассчитать потраченные калории: %v", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
