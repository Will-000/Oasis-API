package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Go Server Initializing...")

	fmt.Println(`
 ________  ________  ________  ___  ________
|\   __  \|\   __  \|\   ____\|\  \|\   ____\
\ \  \|\  \ \  \|\  \ \  \___|\ \  \ \  \___|_
 \ \  \\\  \ \   __  \ \_____  \ \  \ \_____  \
  \ \  \\\  \ \  \ \  \|____|\  \ \  \|____|\  \
   \ \_______\ \__\ \__\____\_\  \ \__\____\_\  \
    \|_______|\|__|\|__|\_________\|__|\_________\
                       \|_________|   \|_________|
    `)

	defer fmt.Println("Go Server Shutdown...")

	for t:=0; t < 10; t++ {
		time.Sleep(time.Second*10)

		fmt.Println("Server Working...")
	}
}
