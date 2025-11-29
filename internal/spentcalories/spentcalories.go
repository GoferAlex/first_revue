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
	//	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	slice := strings.Split(data, ",")
	if len(slice) != 3 {
		return 0, "", 0, fmt.Errorf("длина слайса не равна 3")
	}
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов равно 0")
	}
	durationActive, err := time.ParseDuration(slice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if durationActive <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность активности равна 0")
	}
	return steps, slice[1], durationActive, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, viewActive, durationActive, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch viewActive {
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, durationActive)
		if err != nil {
			return "", err
		}
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, durationActive)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", viewActive, durationActive.Hours(), dist, averageSpeed, calories), nil
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, durationActive)
		if err != nil {
			return "", err
		}
		dist := distance(steps, height)
		averageSpeed := meanSpeed(steps, height, durationActive)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", viewActive, durationActive.Hours(), dist, averageSpeed, calories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("входные параметры некорректны")
	}
	averageSpeed := meanSpeed(steps, height, duration)
	calories := (weight * averageSpeed * duration.Minutes()) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}
