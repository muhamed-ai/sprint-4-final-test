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

	// парсим строку на слайс parts
	parts := strings.Split(data, ",")
	// проверяем что длинна слайса parts равна трём
	if len(parts) != 3 {
		// в ТЗ не указанно конретно как выходить или что возвращать из функции при данной ошибке поэтому просто возвращаю нули по анологии со следующими ошибками
		return 0, "", 0, errors.New("неверный формат данных: ожидается - «шаги, вид активности, продолжительность»")
		// или «return 0, "", 0, nil»
	}

	// записываем в переменную steps первый элемент слайса parts с типом int
	steps, err := strconv.Atoi(parts[0])
	// при возникновении ошибки возвращаем zero values и новую ошибку
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать количество шагов: %w", err)
	}
	// в случае если переменная steps меньше нуля возвращаем zero values и новую ошибку
	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше 0")
	}

	// записываем в переменную duration третий элемент слайса parts с типом time
	duration, err := time.ParseDuration(parts[2])
	// проверка наличия ошибки
	if err != nil {
		return 0, "", 0, fmt.Errorf("не удалось преобразовать продолжительность: %w", err)
	}
	// проверка того что duration больше нуля
	if duration <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, parts[1], duration, nil
}

func distance(steps int, height float64) float64 {

	// расчет длины шага
	stepLength := height * stepLengthCoefficient
	result := float64(steps) * stepLength / mInKm
	return result
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	// проверка что продошжительность больше нуля
	if duration <= 0 {
		return 0
	}

	// вызов функции distance() и запись рузельтата в переменную dist
	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	// парсим строку вызывая функцию parseTraining()
	steps, activity, duration, err := parseTraining(data)
	// проверяем наличие ошибки
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	// проверяем какой вид тренировки был передан и рассчитываем дистанцию, среднюю скорость и калории
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	// если нужна дополнительная проверка, в ТЗ не указанно
	if err != nil {
		log.Println(err)
		return "", err
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	hours := duration.Hours()

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		activity, hours, dist, speed, calories,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// проверяем что бы значения были больше нуля
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше 0")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше 0")
	case height <= 0:
		return 0, errors.New("рост должен быть больше 0")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// проверяем что бы значения были больше нуля
	switch {
	case steps <= 0:
		return 0, errors.New("количество шагов должно быть больше 0")
	case weight <= 0:
		return 0, errors.New("вес должен быть больше 0")
	case height <= 0:
		return 0, errors.New("рост должен быть больше 0")
	case duration <= 0:
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	// рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	// расчитываем кол-во калорий
	calories := (weight * speed * durationInMinutes) / minInH
	return calories * walkingCaloriesCoefficient, nil

}
