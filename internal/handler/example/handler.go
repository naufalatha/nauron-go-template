// Package example is the HTTP edge of the example feature: bind + validate the request,
// call the service, write the response. No business logic here.
// One file per endpoint; routes.go lists them all.
package example

import "github.com/naufalatha/nauron-go-template/internal/service"

type Handler struct {
	svc *service.Example
}

func New(svc *service.Example) *Handler {
	return &Handler{svc: svc}
}
