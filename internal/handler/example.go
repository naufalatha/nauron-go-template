// Package handler is the HTTP edge: bind + validate the request DTO, call the service,
// write the response. No business logic here.
package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/naufalatha/nauron/http/fiberx"

	"github.com/naufalatha/nauron-go-template/internal/model"
	"github.com/naufalatha/nauron-go-template/internal/service"
)

type Example struct {
	svc *service.Example
}

func NewExample(svc *service.Example) *Example {
	return &Example{svc: svc}
}

type createExampleReq struct {
	ID   string `json:"id" validate:"required,max=64"`
	Name string `json:"name" validate:"required,max=100"`
}

// Get GET /api/v1/examples/:id
func (h *Example) Get(c *fiber.Ctx) error {
	e, err := h.svc.Get(c.UserContext(), c.Params("id"))
	if err != nil {
		return err // business error -> its envelope; anything else -> 500, real error logged
	}
	return fiberx.OK(c, e)
}

// Create POST /api/v1/examples {"id":"1","name":"foo"}
func (h *Example) Create(c *fiber.Ctx) error {
	var req createExampleReq
	if err := fiberx.Bind(c, &req); err != nil {
		return err
	}
	e := model.Example{ID: req.ID, Name: req.Name}
	if err := h.svc.Create(c.UserContext(), e); err != nil {
		return err
	}
	return fiberx.Created(c, e)
}
