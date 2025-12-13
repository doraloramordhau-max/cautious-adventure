package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) error {

	if strings.TrimSpace(datastring) == "" {
		return errors.New("входная строка пуста")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("неверный формат данных, ожидается 'шаги,тип тренировки,длительность'")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return errors.New("ошибка парсинга количества шагов: значение должно быть положительным числом")
	}
	t.Steps = steps

	t.TrainingType = strings.TrimSpace(parts[1])

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil || duration <= 0 {
		return errors.New("ошибка парсинга длительности: значение должно быть положительным и в формате time.Duration")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	if t.Steps <= 0 {
		return "", errors.New("шаги должны быть положительным числом")
	}
	if t.Duration <= 0 {
		return "", errors.New("длительность должна быть положительным значением")
	}
	if t.Weight <= 0 {
		return "", errors.New("вес пользователя должен быть положительным значением")
	}
	if t.Height <= 0 {
		return "", errors.New("рост пользователя должен быть положительным значением")
	}

	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий: %v", err)
	}

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories,
	)
	return info, nil
}
