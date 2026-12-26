package controllers

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/presenters"
	"jk-api/internal/container"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func ensureClassInTeacherSchool(scope requestScope, classID int64, getClass func(int64) (*models.MClass, error)) error {
	if !scope.isTeacher {
		return nil
	}

	class, err := getClass(classID)
	if err != nil || class == nil || class.SchoolID != scope.schoolID {
		return domain_err.ErrAksesDitolak
	}
	return nil
}

func GetClassCourses(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid ID")
		}

		scope, err := resolveScope(c, cn)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusForbidden, err)
		}
		if err := ensureClassInTeacherSchool(scope, id, func(classID int64) (*models.MClass, error) {
			return cn.MClassHandler.GetMClassByIDHandler(classID, dto.MClassFilterDto{})
		}); err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusForbidden, "Tidak berhak mengakses kelas dari sekolah lain")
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
