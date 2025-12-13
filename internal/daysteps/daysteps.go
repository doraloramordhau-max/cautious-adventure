package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {

	if strings.TrimSpace(datastring) == "" {
		return errors.New("входная строка пуста")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("неверный формат данных, ожидается 'шаги,длительность'")
	}

	stepsStr := parts[0]
	if stepsStr != strings.TrimSpace(stepsStr) {
		return errors.New("ошибка парсинга количества шагов: значение содержит пробелы в начале или в конце")
	}
	stepsStr = strings.TrimSpace(stepsStr)
	stepsStr = strings.TrimPrefix(stepsStr, "+")
	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return errors.New("ошибка парсинга количества шагов: значение должно быть положительным числом")
	}
	ds.Steps = steps

	durationStr := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return errors.New("ошибка парсинга длительности: значение должно быть положительным и в формате time.Duration")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 {
		return "", errors.New("шаги должны быть положительным числом")
	}
	if ds.Duration <= 0 {
		return "", errors.New("длительность должна быть положительным значением")
	}
	if ds.Weight <= 0 {
		return "", errors.New("вес пользователя должен быть положительным значением")
	}
	if ds.Height <= 0 {
		return "", errors.New("рост пользователя должен быть положительным значением")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий: %v", err)
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)
	return info, nil
}
