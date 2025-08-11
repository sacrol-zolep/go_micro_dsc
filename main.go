package main

import (
	"fmt"
	"log"
	"net/http"

	"go-micro.dev/v5/web"
)

func GetInfo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Test ok")
}

func main() {
	service := web.NewService(
		web.Name("servicioTest"),
		web.Address(":8080"),
	)

	service.Init()

	// http://localhost:8080/test
	http.HandleFunc("/test", GetInfo)

	service.Handle("/", http.DefaultServeMux)

	if err := service.Run(); err != nil {
		log.Fatal(err)
	}
}
