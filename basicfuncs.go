package basicfuncs

import (
	"errors"
	"fmt"
	"os"
)

func CreateFile(fileName string) {
	if _, err := os.Stat(fileName); errors.Is(err, os.ErrNotExist) {
		newresponsefile, err := os.Create(fileName)
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}
		defer newresponsefile.Close()
	} else {
		os.Remove(fileName)
		newresponsefile, err := os.Create(fileName)
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}
		defer newresponsefile.Close()
	}

}
