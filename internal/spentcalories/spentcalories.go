package spentcalories

import (
	"errors"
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

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	//разделение строки
	parts := strings.Split(data, ",")

	//проверка длины
	if len(parts) != 3 {
		return 0, "", 0, errors.New("error Format")
	}

	//парсинг шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("error Format")
	}

	//парсинг длительности
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("error Format")
	}

	//возврат количество шагов, продолжительности и nil
	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	//длина шага
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	return distanceMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	//проверка duration
	if duration <= 0 {
		return 0
	}

	//вычисление дистанции
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	//получение данных и обработка возможных ошибок
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var (
		dist     float64
		speed    float64
		calories float64
	)

	//парсинг вида тренировки
	switch activity {
	case "Бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)

	case "Ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	//проверка ошибки
	if err != nil {
		log.Println(err)
		return "", err
	}

	//формат вывода
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity,
		duration.Hours(),
		dist,
		speed,
		calories,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	//проверка входных данных
	if steps <= 0 {
		return 0, errors.New("error steps")
	}
	if weight <= 0 {
		return 0, errors.New("error weight")
	}
	if height <= 0 {
		return 0, errors.New("error height")
	}
	if duration <= 0 {
		return 0, errors.New("error duration")
	}

	//средняя скорость
	speed := meanSpeed(steps, height, duration)

	//рассчёт и возврат калорий
	minutes := duration.Minutes()

	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	//проверка входных данных
	if steps <= 0 {
		return 0, errors.New("error steps")
	}
	if weight <= 0 {
		return 0, errors.New("error weight")
	}
	if height <= 0 {
		return 0, errors.New("error height")
	}
	if duration <= 0 {
		return 0, errors.New("error duration")
	}

	//средняя скорость
	speed := meanSpeed(steps, height, duration)

	//рассчёт калорий
	minutes := duration.Minutes()

	calories := (weight * speed * minutes) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil
}
