package main

import (
	"context"
	"fmt"
	"log"

	"go-micro.dev/v5"
	"go-micro.dev/v5/client"
	"go-micro.dev/v5/metadata"
)

type ServRequest struct{}

type ServResponse struct{}

func main() {
	service := micro.NewService(micro.Name("data.cliente"))

	service.Init()

	ctx := metadata.NewContext(context.Background(), map[string]string{
		"Token": "valid-token",
	})

	req := client.NewRequest("Datos", "Servicio.Datos", &ServRequest{})
	resp := &ServResponse{}

	if err := service.Client().Call(ctx, req, resp); err != nil {
		log.Fatalf("Error llamando servicio Data: %v", err)
	}

	fmt.Println("Servicio Data invocado correctamente")
}
