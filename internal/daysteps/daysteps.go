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
	slice := strings.Split(data, ",")
	if len(slice) != 2 {
		return 0, 0, fmt.Errorf("длина слайса не равна 2")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов равно 0")
	}
	durationWalk, err := time.ParseDuration(slice[1])
	if err != nil {
		return 0, 0, err
	}
	if durationWalk <= 0 {
		return 0, 0, fmt.Errorf("продолжительность прогулки равна 0")
	}
	return steps, durationWalk, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, durationWalk, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps == 0 {
		return ""
	}
	distanceKm := float64(steps) * stepLength / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, durationWalk)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calories)
}
