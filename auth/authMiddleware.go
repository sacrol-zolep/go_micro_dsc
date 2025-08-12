package main

import (
	"context"
	"errors"

	"go-micro.dev/v5/metadata"
	"go-micro.dev/v5/server"
)

func Authmiddleware() server.HandlerWrapper {
	return func(h server.HandlerFunc) server.HandlerFunc {
		return func(ctx context.Context, req server.Request, resp interface{}) error {
			meta, ok := metadata.FromContext(ctx)
			if !ok {
				return errors.New("No se encuentra peticion de auth metadata.")
			}

			token, ok := meta["Token"]
			if !ok || token != "valid-token" {
				return errors.New("Token invalido o perdido.")
			}

			return h(ctx, req, resp)
		}
	}
}
