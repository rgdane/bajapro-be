package controllers

import (
	"errors"
	"strconv"

	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/presenters"
	"jk-api/internal/container"
	"jk-api/pkg/services/v1"

	"github.com/gofiber/fiber/v2"
)

func CreateTEssayAnswer(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		var input dto.TEssayAnswerCreateDto
		if err := c.BodyParser(&input); err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid request")
		}
		result, err := cn.TEssayAnswerHandler.CreateTEssayAnswerHandler(&input, userID)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, result)
	}
}

func GetTEssayAnswersByEssayQuestionIDAndUserID(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		essayQuestionID, err := strconv.ParseInt(c.Params("essayQuestionID"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid essay question ID")
		}
		userID := c.Locals("user_id").(int64)
		filter := dto.TEssayAnswerFilterDto{
			Preload: c.Query("preload", "false") == "true",
		}
		data, err := cn.TEssayAnswerHandler.GetTEssayAnswersByEssayQuestionIDAndUserIDHandler(filter, essayQuestionID, userID)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, data)
	}
}

func UpdateOwnTEssayAnswer(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid essay answer ID")
		}
		var input dto.TEssayAnswerUpdateDto
		if err := c.BodyParser(&input); err != nil || input.Answer == "" {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid request")
		}
		result, err := cn.TEssayAnswerHandler.UpdateOwnTEssayAnswerHandler(id, userID, &input)
		if err != nil {
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, result)
	}
}

func ReviewTEssayAnswer(cn *container.AppContainer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, _ := c.Locals("user_id").(int64)
		role, _ := c.Locals("role").(string)
		isAdmin := role == "admin"

		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid essay answer ID")
		}

		var input dto.TEssayAnswerReviewDto
		if err := c.BodyParser(&input); err != nil {
			return presenters.ErrorResponseWithMessage(c, fiber.StatusBadRequest, "Invalid request")
		}

		result, err := cn.TEssayAnswerHandler.ReviewEssayAnswerHandler(id, userID, isAdmin, &input)
		if err != nil {
			if errors.Is(err, services.ErrEssayAnswerForbidden) {
				return presenters.ErrorResponseWithMessage(c, fiber.StatusForbidden, err.Error())
			}
			return presenters.ErrorResponse(c, fiber.StatusInternalServerError, err)
		}
		return presenters.SuccessResponse(c, result)
	}
}
