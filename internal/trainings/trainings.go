package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/errorsx"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parsedData := strings.Split(datastring, ",")
	if len(parsedData) != 3 {
		return errorsx.ErrWrongNumberOfElements
	}

	var steps int
	steps, err = strconv.Atoi(parsedData[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errorsx.ErrNegativeSteps
	}
	t.Steps = steps

	t.TrainingType = parsedData[1]

	var duration time.Duration
	duration, err = time.ParseDuration(parsedData[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errorsx.ErrNegativeDuration
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	form := `Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f`
	var spentCalories float64
	var errSpentCalories error
	switch t.TrainingType {
	case "Бег":
		spentCalories, errSpentCalories = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		spentCalories, errSpentCalories = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errorsx.ErrUnknownAcrivityType
	}
	if errSpentCalories != nil {
		return "", errSpentCalories
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	return fmt.Sprintf(form+"\n", t.TrainingType, t.Duration.Hours(), distance, speed, spentCalories), nil
}
