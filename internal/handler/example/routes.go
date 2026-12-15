package example

import (
	"github.com/gofiber/fiber/v3"

	"github.com/naufalatha/nauron/http/fiberx"
)

// Routes registers this feature's routes under api (/api/v1).
// For routes that need a logged-in user: api.Group("/examples", middleware.AuthUser()).
func (h *Handler) Routes(api *fiberx.RouteGroup) {
	r := api.Group("/examples")
	r.Handle(fiber.MethodGet, "/:id", h.Get)
	r.Handle(fiber.MethodPost, "", h.Create)
}
