package daysteps

import (
	"errors"
	"fmt"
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

	// парсинг строки на слайс
	parts := strings.Split(data, ",")
	// проверка наличия в слайсе минимум двех элементов
	if len(parts) != 2 {
		// в ТЗ не указанны дальнейшие действия после проверки длинны слайса поэтому просто возвращаю нули, аналогично дальше в других случаях
		return 0, 0, errors.New("неверный формат данных: ожидается - «шаги, продолжительность»")
		// или «return 0, 0, errors.New("...")»
		// или использовать «return 0, 0, err» просто в задании конкретно не указано что можно что нельзя использовать, если что простите
		// для проверок ниже аналогично можно возвращать «return 0, 0, err» || «return 0, 0, errors.New("...")»
	}

	// преобразование первого элемента слайса parts в тип int
	steps, err := strconv.Atoi(parts[0])
	// проверка что преобразование прошло успешно
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать количество шагов: %w", err)
	}

	// проверка того что кол-во шагов больше нуля
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше 0")
	}

	// преобразование второго элемента слайса parts в тип time
	duration, err := time.ParseDuration(parts[1])
	// проверка того что преобразование строки в тип time прошло успешон
	if err != nil {
		return 0, 0, fmt.Errorf("не удалось преобразовать продолжительность прогулки: %w", err)
	}
	if duration <= 0 {
		return 0, 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {

	// вызов функции parsePackage()
	steps, duration, err := parsePackage(data)
	// проверка наличия ошибки при вызове функции parsePackage()
	if err != nil {
		fmt.Println(err)
		// либо log.Println(err)
		return ""
	}
	// проверка того что бы значение steps было больше нуля
	if steps <= 0 {
		return ""
	}

	// вычисление дистанции прогулки в киллометрах
	distanceInKm := float64(steps) * stepLength / mInKm

	// вызов функции WalkingSpentCalories() из пакета spentcalories
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	// проверка наличия ошибки при вызове функции WalkingSpentCalories()
	// "если нужна" просто в ТЗ не указанно что ее нужно добавлять
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceInKm, calories)

}
