package main

import (
	"context"
	"fmt"
	"log"

	"go-micro.dev/v5"
	"go-micro.dev/v5/client"
)

func main() {
	service := micro.NewService(micro.Name("Servicio2"))
	service.Init()

	cnt := "application/json"
	req := service.Client().NewRequest("servicio1", "Info.Datos", &map[string]interface{}{}, client.WithContentType(cnt))
	resp := &map[string]interface{}{}

	if err := service.Client().Call(context.Background(), req, resp); err != nil {
		log.Fatalf("Error llamando al servicio 1: %v", err)
	}

	fmt.Println("LLamado al servicio 1 corecto!")
}
