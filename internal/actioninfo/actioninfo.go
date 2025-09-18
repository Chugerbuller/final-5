package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err.Error())
			continue
		}
		output, err := dp.ActionInfo()
		if err != nil {
			log.Println(err.Error())
			continue
		}
		fmt.Print(output)
	}
}
