package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

// Register memasang middleware dasar aplikasi (Recover, RequestID, Logger, CORS) pada instance Fiber.
func Register(app *fiber.App, allowedOrigins string) {
	app.Use(Recover())
	app.Use(RequestID())
	app.Use(Logger())
	app.Use(CORS(allowedOrigins))
}

// Recover mencegah panic tak terduga menghentikan proses server secara tiba-tiba.
func Recover() fiber.Handler {
	return recover.New()
}

// RequestID menambahkan header X-Request-ID pada setiap request untuk memudahkan pelacakan log.
func RequestID() fiber.Handler {
	return requestid.New()
}

// Logger mencatat ringkasan request HTTP (status, durasi, method, path, dan request ID)
// tanpa mencatat body atau header sensitif.
func Logger() fiber.Handler {
	return logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path} (req_id=${locals:requestid})\n",
	})
}

// CORS mengatur izin akses lintas origin untuk frontend web app.
func CORS(allowedOrigins string) fiber.Handler {
	origins := strings.TrimSpace(allowedOrigins)
	if origins == "" {
		origins = "http://localhost:5173,http://localhost:3000"
	}

	return cors.New(cors.Config{
		AllowOrigins: origins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,Idempotency-Key",
	})
}
