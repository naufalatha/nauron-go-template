package example

import (
	"github.com/gofiber/fiber/v3"

	"github.com/naufalatha/nauron/http/fiberx"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

type createReq struct {
	ID   string `json:"id" validate:"required,max=64"`
	Name string `json:"name" validate:"required,max=100"`
}

// Create POST /api/v1/examples {"id":"1","name":"foo"}
func (h *Handler) Create(c fiber.Ctx) error {
	var req createReq
	if err := fiberx.Bind(c, &req); err != nil {
		return err
	}
	e := model.Example{ID: req.ID, Name: req.Name}
	if err := h.svc.Create(c.Context(), e); err != nil {
		return err
	}
	return fiberx.Created(c, e)
}
