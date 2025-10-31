package main

import (
	"fmt"

	"github.com/milyrock/Shop/internal/config"
)

func main() {
	fmt.Println("Hello from our shop!")

	config, err := config.ReadConfig("./config/config.yaml")
	if err != nil {
		fmt.Println("Couldn't read the config", err)
	}
	fmt.Println("-------[DEBUG]-----", config)
}
