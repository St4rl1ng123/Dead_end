package daysteps

import (
	"errors"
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
	// TODO: реализовать функцию
	//разделение строки
	parts := strings.Split(data, ",")

	//проверка длины
	if len(parts) != 2 {
		return 0, 0, errors.New("error Format")
	}

	//парсинг шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("error Format")
	}

	//проверка шагов
	if steps <= 0 {
		return 0, 0, errors.New("error steps")
	}

	//парсинг длительности
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, errors.New("error Format")
	}

	//возврат количество шагов, продолжительности и nil
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	//парсинг данных
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	//проверка шагов
	if steps <= 0 {
		return ""
	}

	//дистанция в метрах
	distanceMeters := float64(steps) * stepLength

	//перевод в километры
	distanceKm := distanceMeters / mInKm

	//калории
	calories, err := spentcalories.WalkingSpentCalories(
		steps,
		weight,
		height,
		duration,
	)
	if err != nil {
		log.Println(err)
		return ""
	}

	//формирование строки
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distanceKm,
		calories,
	)
}
