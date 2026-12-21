package controllers

import (
	"errors"
	"strconv"

	"jk-api/api/http/presenters"
	"jk-api/internal/container"
	"jk-api/pkg/services/v1"

	"github.com/gofiber/fiber/v2"
)

func GetTeacherDashboard(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		teacherID, ok := c.Locals("user_id").(int64)
		if !ok || teacherID == 0 {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusUnauthorized, "Unauthorized")
		}

		var classID *int64
		if val := c.Query("classId"); val != "" {
			if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
				classID = &parsed
			}
		}

		var courseID int64
		if val := c.Query("courseId"); val != "" {
			if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
				courseID = parsed
			}
		}

		data, err := cn.TeacherDashboardHandler.GetTeacherDashboardHandler(
			teacherID,
			classID,
			courseID,
		)
		if err != nil {
			if errors.Is(err, services.ErrTeacherClassForbidden) {
				return presenters.ErrorResponseWithMessage(c, fiber.StatusForbidden, err.Error())
			}
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}

		return presenters.SuccessResponse(c, data)
	}
}
