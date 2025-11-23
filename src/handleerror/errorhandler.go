package handleerror

import "fmt"

func Handler(err error) {
	if err != nil {
		fmt.Println("Some error occurred : ", err)
	}
}
