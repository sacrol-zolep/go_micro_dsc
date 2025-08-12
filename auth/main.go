package main

import (
	"context"
	"fmt"

	"go-micro.dev/v5"
)

type Servicio struct{}

type ServRequest struct{}

type ServResponse struct{}

func (s *Servicio) Datos(ctx context.Context, req *ServRequest, resp *ServResponse) error {
	fmt.Println("Servicio Datos invocado")
	return nil
}

func main() {
	service := micro.NewService(
		micro.Name("Datos"),
		micro.WrapHandler(Authmiddleware()),
	)

	service.Init()

	if err := micro.RegisterHandler(service.Server(), new(Servicio)); err != nil {
		fmt.Println(err)
		return
	}

	if err := service.Run(); err != nil {
		fmt.Println(err)
	}
}
