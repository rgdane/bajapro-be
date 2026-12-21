package controllers

import (
	"errors"
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/presenters"
	"jk-api/internal/container"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetMyCourse(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		filter := dto.TStudentCourseFilterDto{
			Preload: c.Query("preload", "false") == "true",
		}

		data, err := cn.TStudentCourseHandler.GetMyCoursesHandler(userID, filter)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, data)
	}
}

func GetTStudentCourseByID(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid course ID")
		}

		filter := dto.TStudentCourseFilterDto{
			Preload: c.Query("preload", "false") == "true",
		}

		data, err := cn.TStudentCourseHandler.GetTStudentCourseByIDHandler(filter, userID, id)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, data)
	}
}

func EnrollCourse(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)

		courseID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(
				c,
				fiber.StatusBadRequest,
				"Invalid course id",
			)
		}

		result, err := cn.TStudentCourseHandler.
			EnrollTStudentCourseHandler(userID, courseID)

		if err != nil {
			return presenters.ErrorResponse(
				c,
				fiber.StatusInternalServerError,
				err,
			)
		}

		return presenters.SuccessResponse(c, result)
	}
}

func GetLeaderboard(
	cn *container.AppContainer,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		courseID, err := strconv.ParseInt(
			c.Query("course_id"),
			10,
			64,
		)
		if err != nil || courseID <= 0 {
			return presenters.ErrorResponse(
				c,
				fiber.StatusBadRequest,
				errors.New("course_id tidak valid"),
			)
		}

		var classID *int64

		if rawClassID := c.Query("class_id"); rawClassID != "" {
			parsedClassID, parseErr := strconv.ParseInt(
				rawClassID,
				10,
				64,
			)
			if parseErr != nil || parsedClassID <= 0 {
				return presenters.ErrorResponse(
					c,
					fiber.StatusBadRequest,
					errors.New("class_id tidak valid"),
				)
			}

			classID = &parsedClassID
		}

		result, err :=
			cn.TStudentCourseHandler.GetLeaderboardHandler(
				courseID,
				classID,
			)

		if err != nil {
			return presenters.ErrorResponse(
				c,
				fiber.StatusInternalServerError,
				err,
			)
		}

		return presenters.SuccessResponse(c, result)
	}
}
func GetDashboard(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		
		result, err := cn.TStudentCourseHandler.GetDashboardHandler(userID)

		if err != nil {
			return presenters.ErrorResponse(
				c,
				fiber.StatusInternalServerError,
				err,
			)
		}

		return presenters.SuccessResponse(c, result)
	}
}

func GetCourseProgress(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		studentID := c.Locals("user_id").(int64)

		courseID, err := strconv.ParseInt(
			c.Query("courseId"),
			10,
			64,
		)
		if err != nil || courseID <= 0 {
			return presenters.ErrorResponseWithMessage(
				c,
				fiber.StatusBadRequest,
				"Invalid course id",
			)
		}

		result, err := cn.TStudentCourseHandler.
			GetCourseProgressHandler(studentID, courseID)

		if err != nil {
			return presenters.ErrorResponse(
				c,
				fiber.StatusInternalServerError,
				err,
			)
		}

		if result == nil {
			return c.Status(fiber.StatusOK).JSON(nil)
		}

		return presenters.SuccessResponse(c, result)
	}
}

func resolveReportStudentID(c *fiber.Ctx, cn *container.AppContainer) (int64, int, error) {
	requesterID := c.Locals("user_id").(int64)
	role, _ := c.Locals("role").(string)

	if role == "student" {
		return requesterID, 0, nil
	}

	studentID, err := strconv.ParseInt(c.Query("studentId"), 10, 64)
	if err != nil || studentID <= 0 {
		return 0, fiber.StatusBadRequest, errors.New("studentId tidak valid")
	}

	if role == "teacher" {
		classes, err := cn.MClassHandler.GetAllMClassesHandler(dto.MClassFilterDto{TeacherID: &requesterID})
		if err != nil {
			return 0, fiber.StatusInternalServerError, err
		}
		student, err := cn.UserHandler.GetUserByIDHandler(studentID, dto.UserFilterDto{})
		if err != nil || student.Role != "student" || student.ClassID == nil {
			return 0, fiber.StatusForbidden, errors.New("Siswa bukan anggota kelas yang Anda ajar")
		}
		for _, class := range classes {
			if class.ID == *student.ClassID {
				return studentID, 0, nil
			}
		}
		return 0, fiber.StatusForbidden, errors.New("Siswa bukan anggota kelas yang Anda ajar")
	}

	return studentID, 0, nil
}

func GetCourseReport(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		studentID, status, err := resolveReportStudentID(c, cn)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, status, err.Error())
		}

		courseID, err := strconv.ParseInt(
			c.Query("courseId"),
			10,
			64,
		)
		if err != nil || courseID <= 0 {
			return presenters.ErrorResponseWithMessage(
				c,
				fiber.StatusBadRequest,
				"Invalid course id",
			)
		}

		result, err := cn.TStudentCourseHandler.
			GetCourseReportHandler(studentID, courseID)
		if err != nil {
			return presenters.ErrorResponse(
				c,
				fiber.StatusInternalServerError,
				err,
			)
		}

		return presenters.SuccessResponse(c, result)
	}
}

func GetSubLessonReport(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		studentID, status, err := resolveReportStudentID(c, cn)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, status, err.Error())
		}

		courseID, err := strconv.ParseInt(c.Query("courseId"), 10, 64)
		if err != nil || courseID <= 0 {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid course id")
		}
		subLessonID, err := strconv.ParseInt(c.Query("subLessonId"), 10, 64)
		if err != nil || subLessonID <= 0 {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid sub lesson id")
		}

		result, err := cn.TStudentCourseHandler.GetSubLessonReportHandler(studentID, courseID, subLessonID)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, result)
	}
}
