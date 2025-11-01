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
	if datastring == "" {
		return errors.New("пустая строка данных")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("неверный формат данных: ожидается 3 параметра")
	}

	stepsStr := parts[0]
	if stepsStr == "" {
		return errors.New("количество шагов не может быть пустым")
	}

	if strings.ContainsAny(stepsStr, " \t\n\r") {
		return errors.New("неверный формат количества шагов")
	}

	cleanStepsStr := stepsStr
	if strings.HasPrefix(cleanStepsStr, "+") {
		cleanStepsStr = cleanStepsStr[1:]
	}

	if cleanStepsStr == "" {
		return errors.New("неверный формат количества шагов")
	}

	for _, char := range cleanStepsStr {
		if char < '0' || char > '9' {
			return errors.New("неверный формат количества шагов")
		}
	}

	steps, err := strconv.Atoi(cleanStepsStr)
	if err != nil {
		return errors.New("неверный формат количества шагов")
	}
	if steps <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}

	trainingType := parts[1]
	if trainingType == "" {
		return errors.New("тип тренировки не может быть пустым")
	}

	durationStr := parts[2]
	if durationStr == "" {
		return errors.New("продолжительность не может быть пустой")
	}

	if strings.ContainsAny(durationStr, " \t\n\r") {
		return errors.New("неверный формат продолжительности")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return errors.New("неверный формат продолжительности")
	}
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	if t.Steps <= 0 {
		return "", errors.New("количество шагов должно быть положительным")
	}
	if t.Duration <= 0 {
		return "", errors.New("продолжительность должна быть положительной")
	}
	if t.Weight <= 0 {
		return "", errors.New("вес должен быть положительным")
	}
	if t.Height <= 0 {
		return "", errors.New("рост должен быть положительным")
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
	result += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}

func (t Training) Print() {
	t.Personal.Print()
}
