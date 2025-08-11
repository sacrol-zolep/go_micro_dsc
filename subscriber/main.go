package main

import (
	"fmt"
	"log"

	"go-micro.dev/v5"
	"go-micro.dev/v5/broker"
)

func main() {
	service := micro.NewService(micro.Name("ejemplo.sub"))
	service.Init()

	if err := broker.Connect(); err != nil {
		log.Fatalf("Error conexion Broker-sub: %v", err)
	}

	_, err := broker.Subscribe("ejemplo.topic", func(p broker.Event) error {
		fmt.Printf("Mensaje recibido: %s \n", string(p.Message().Body))
		return nil
	})
	if err != nil {
		log.Fatalf("Error en suscripcion: %v", err)
	}

	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
}
