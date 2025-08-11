package main

import (
	"log"

	"go-micro.dev/v5"
)

func main() {
	service := micro.NewService(
		micro.Name("servicioTest"),
		micro.Address(":8080"),
	)

	service.Init()

	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
}
