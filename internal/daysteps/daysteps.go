package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	errSplit        = errors.New("nvalid format of data")
	errSteps        = errors.New("steps can`t be <= 0")
	errDuration     = errors.New("duration can`t be == 0")
	errInvalidParam = errors.New("all params must be > 0")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	temp := strings.Split(datastring, ",")

	if len(temp) != 2 {
		return errSplit
	}

	steps, err := strconv.Atoi(temp[0])

	if err != nil {
		return err
	}
	if steps <= 0 {
		return errSteps
	}

	duration, err := time.ParseDuration(temp[1])

	if err != nil {
		return err
	}
	if duration <= 0 {
		return errDuration
	}
	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	var err error
	if ds.Steps <= 0 || ds.Duration <= 0 {
		log.Println(errInvalidParam.Error())
		return "", errInvalidParam
	}
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	callories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		fmt.Println(err)
		return "", err
	}

	result := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, distance, callories)

	return result, nil
}
