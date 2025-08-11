package main

import (
	"log"
	"time"

	"go-micro.dev/v5"
	"go-micro.dev/v5/broker"
)

func main() {
	service := micro.NewService(micro.Name("ejemplo.pub"))
	service.Init()

	if err := broker.Connect(); err != nil {
		log.Fatalf("Error en conexion de Broker: %v", err)
	}

	go func() {
		t := time.NewTicker(5 * time.Second)
		for {
			select {
			case <-t.C:
				msg := &broker.Message{
					Header: map[string]string{"id": "1"},
					Body:   []byte("Mensaje desde Pub!"),
				}
				if err := broker.Publish("ejemplo.topic", msg); err != nil {
					log.Printf("Error pub: %v", err)
				}
			}
		}
	}()

	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
}
