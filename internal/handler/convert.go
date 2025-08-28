package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/project/converter-service/internal/models"
	"github.com/project/converter-service/internal/service"
)

// Convert handles /convert endpoint
func Convert(c *fiber.Ctx) error {
	// read body
	body := c.Body()
	if len(body) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, errEmptyBody.Error())
	}

	// validate content-type
	ct := string(c.Context().Request.Header.ContentType())
	ct = strings.ToLower(strings.TrimSpace(ct))
	if ct != models.ContentTypeJSON && ct != models.ContentTypeXML {
		return fiber.NewError(fiber.StatusBadRequest, errInvalidType.Error())
	}

	out, outCT, err := service.Convert(body, ct)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	// set response content-type
	c.Set(fiber.HeaderContentType, outCT)

	return c.Send(out)
}
