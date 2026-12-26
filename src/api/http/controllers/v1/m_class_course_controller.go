package controllers

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/presenters"
	"jk-api/internal/container"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetClassCourses(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid ID")
		}

		if _, err := resolveScope(c, cn); err != nil {
			return presenters.ErrorResponse(c, fiber.StatusForbidden, err)
		}

		courseIDs, err := cn.ClassCourseHandler.GetClassCoursesHandler(id)
		if err != nil {
			return presenters.ErrorResponse(c, resourceErrorStatus(err), err)
		}
		return presenters.SuccessResponse(c, dto.ClassCourseResponseDto{
			ClassID:   id,
			CourseIDs: courseIDs,
		})
	}
}

func SetClassCourses(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid ID")
		}

		var input dto.SetClassCoursesDto
		if err := c.BodyParser(&input); err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid request")
		}

		scope, err := resolveScope(c, cn)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusForbidden, err)
		}

		actorID, _ := c.Locals("user_id").(int64)
		isAdmin := !scope.isTeacher

		if err := cn.ClassCourseHandler.SetClassCoursesHandler(actorID, isAdmin, id, input.CourseIDs); err != nil {
			return presenters.ErrorResponse(c, resourceErrorStatus(err), err)
		}
		return presenters.SuccessResponse(c, dto.ClassCourseResponseDto{
			ClassID:   id,
			CourseIDs: input.CourseIDs,
		})
	}
}
