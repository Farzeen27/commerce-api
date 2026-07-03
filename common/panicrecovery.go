package common

import (
	"log"
	"runtime/debug"
)

func PanicRecovery(module string, method string) {

	if r := recover(); r != nil {

		log.Println("------ PANIC RECOVERED ------")
		log.Println("Module :", module)
		log.Println("Method :", method)
		log.Println("Error  :", r)
		log.Println("Stack  :", string(debug.Stack()))
		log.Println("-----------------------------")
	}
}
