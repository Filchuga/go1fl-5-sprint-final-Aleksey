package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"

	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	split := strings.Split(datastring, ",")
	if len(split) != 3 {
		return fmt.Errorf("ошибка: введите данные с тремя значениями, введено %d\n", len(split))
	}
	steps, err := strconv.Atoi(split[0]) // Преобразуем число шагов в int
	if err != nil {
		return fmt.Errorf("ошибка преобразования количества шагов: %v\n", err)
	}

	t.Steps = steps
	t.TrainingType = split[1]

	duration, err := time.ParseDuration(split[2]) // Преобразуем продолжительность активности в time.Duration
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности прогулки: %v\n", err)
	}

	t.Duration = duration

	// Проверяем введенные данные
	if steps <= 0 || duration <= 0 {
		return fmt.Errorf("количество шагов и продолжительность активности должно быть больше 0, введено %d, %v\n", steps, duration)
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var totalCalories float64
	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Входные параметры должны быть больше 0\nУ вас: шаги %d, вес %.2f кг, рост %.2f м, время активности %v\n", t.Steps, t.Weight, t.Height, t.Duration)
		}
		totalCalories += calories
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Входные параметры должны быть больше 0\nУ вас: шаги %d, вес %.2f кг, рост %.2f м, время активности %v\n", t.Steps, t.Weight, t.Height, t.Duration)
		}
		totalCalories += calories
	default:
		return "", fmt.Errorf("Неизвестный тип тренировки\n")
	}
	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, totalCalories)
	return info, nil
}
