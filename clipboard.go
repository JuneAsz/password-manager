package main

import (
	"fmt"

	"github.com/atotto/clipboard"
)

func SetClipboardContent(password string) {
	err := clipboard.WriteAll(password)
	if err != nil {
		fmt.Println("Error! ", err)
	}

}
