package main

import (
	"context"
	"fmt"

	"go-micro.dev/v5"
)

type Info struct{}

func (i *Info) Datos(ctx context.Context, req *interface{}, rsp *interface{}) error {
	fmt.Println("Servicio Datos invocado")
	return nil
}

func main() {
	service := micro.NewService(
		micro.Name("servicio1"),
	)

	service.Init()

	micro.RegisterHandler(service.Server(), new(Info))

	if err := service.Run(); err != nil {
		fmt.Println(err)
	}
}
