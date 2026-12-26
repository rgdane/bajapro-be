package routes

import (
	"jk-api/api/http/controllers/v1"
	"jk-api/api/http/middleware"
	"jk-api/internal/container"

	"github.com/gofiber/fiber/v2"
)

func TeacherDashboardRoute(router fiber.Router, c *container.AppContainer) {
	app := router.Group("teacher", middleware.JWTMiddleware())
	app.Get("/dashboard", middleware.RequireRole("teacher"), controllers.GetTeacherDashboard(c))
	app.Get("/material-tree", middleware.RequireRole("teacher", "admin"), controllers.GetTeacherCourseMaterialTree(c))
}
