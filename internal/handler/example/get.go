package example

import (
	"github.com/gofiber/fiber/v3"

	"github.com/naufalatha/nauron/http/fiberx"
)

// Get GET /api/v1/examples/:id
func (h *Handler) Get(c fiber.Ctx) error {
	e, err := h.svc.Get(c.Context(), c.Params("id"))
	if err != nil {
		return err // business error -> its envelope; anything else -> 500, real error logged
	}
	return fiberx.OK(c, e)
}
