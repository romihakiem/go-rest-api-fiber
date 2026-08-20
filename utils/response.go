package utils

import "github.com/gofiber/fiber/v2"

// Response adalah bentuk standar semua response API.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Success dan Fail mengembalikan error dari c.JSON, sesuai signature
// fiber.Handler yang wajib mengembalikan error. Handler tinggal
// `return utils.Fail(c, ...)`.
func Success(c *fiber.Ctx, status int, message string, data interface{}) error {
	return c.Status(status).JSON(Response{Success: true, Message: message, Data: data})
}

func Fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(Response{Success: false, Error: message})
}
