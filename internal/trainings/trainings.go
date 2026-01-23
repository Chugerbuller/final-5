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

var (
	errInvalidFormat = errors.New("invalid format of data")
	errSteps         = errors.New("steps can`t be <= 0")
	errDuration      = errors.New("duration can`t be == 0")
	errInvalidAction = errors.New("unknow type of traning")
	errInvalidParam  = errors.New("all params must be > 0")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	temp := strings.Split(datastring, ",")

	if len(temp) != 3 {
		return errInvalidFormat
	}

	steps, err := strconv.Atoi(temp[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errSteps
	}

	trainingType := temp[1]

	duration, err := time.ParseDuration(temp[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errDuration
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var err error

	if t.Steps <= 0 && t.Duration <= 0 {
		return "", errInvalidParam
	}
	var (
		durationInHours = t.Duration.Hours()
		distance        = spentenergy.Distance(t.Steps, t.Height)
		meanSpeed       = spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
		callories       = 0.0
	)
	switch t.TrainingType {
	case "Бег":
		callories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		callories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errInvalidAction
	}
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(`Тип тренировки: %v
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, durationInHours, distance, meanSpeed, callories)
	return result, nil
}
