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
	if datastring == "" {
		return errors.New("пустая строка данных")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("неверный формат данных: ожидается 2 параметра")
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

	durationStr := parts[1]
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

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", errors.New("количество шагов должно быть положительным")
	}
	if ds.Duration <= 0 {
		return "", errors.New("продолжительность должна быть положительной")
	}
	if ds.Weight <= 0 {
		return "", errors.New("вес должен быть положительным")
	}
	if ds.Height <= 0 {
		return "", errors.New("рост должен быть положительным")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result, nil
}

func (ds DaySteps) Print() {
	ds.Personal.Print()
}
