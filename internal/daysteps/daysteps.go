package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/errorsx"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parsedData := strings.Split(datastring, ",")
	if len(parsedData) != 2 {
		return errorsx.ErrWrongNumberOfElements
	}

	steps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errorsx.ErrNegativeSteps
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parsedData[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errorsx.ErrNegativeDuration
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	form := `Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.`

	if ds.Steps <= 0 {
		return "", errorsx.ErrNegativeSteps
	}

	if ds.Duration <= 0 {
		return "", errorsx.ErrNegativeDuration
	}

	if ds.Height <= 0 {
		return "", errorsx.ErrNegativeHeight
	}

	if ds.Weight <= 0 {
		return "", errorsx.ErrNegativeWeight
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != err {
		return "", err
	}

	return fmt.Sprintf(form+"\n", ds.Steps, distance, spentCalories), nil
}
