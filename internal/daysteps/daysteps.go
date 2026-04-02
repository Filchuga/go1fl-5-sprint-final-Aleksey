package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"

	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	split := strings.Split(datastring, ",")
	if len(split) != 2 {
		return fmt.Errorf("ошибка: введите данные с двумя значениями, введено %d\n", len(split))
	}
	steps, err := strconv.Atoi(split[0]) // Преобразуем число шагов в int
	if err != nil {
		return fmt.Errorf("ошибка преобразования количества шагов: %v\n", err)
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(split[1]) // Преобразуем продолжительность активности в time.Duration
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности прогулки: %v\n", err)
	}

	ds.Duration = duration

	if steps <= 0 || duration <= 0 {
		return fmt.Errorf("количество шагов и продолжительность активности должно быть больше 0, введено %d, %v\n", steps, duration)
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	totalCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Входные параметры должны быть больше 0\nУ вас: шаги %d, вес %.2f кг, рост %.2f м, время активности %v\n", ds.Steps, ds.Weight, ds.Height, ds.Duration)
	}
	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, totalCalories)
	return info, nil
}
