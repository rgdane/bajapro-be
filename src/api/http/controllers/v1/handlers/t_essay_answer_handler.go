package handlers

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/controllers/v1/mapper"
	"jk-api/internal/database/models"
	"jk-api/pkg/services/v1"
)

type TEssayAnswerHandler struct {
	Service services.TEssayAnswerService
}

func NewTEssayAnswerHandler(service services.TEssayAnswerService) *TEssayAnswerHandler {
	return &TEssayAnswerHandler{Service: service}
}

func (h *TEssayAnswerHandler) CreateTEssayAnswerHandler(
	input *dto.TEssayAnswerCreateDto,
	userID int64,
) (*dto.TEssayAnswerResponseDto, error) {

	db := h.Service.GetDB().Begin()
	committed := false

	defer func() {
		if r := recover(); r != nil {
			db.Rollback()
			panic(r)
		}

		if !committed {
			db.Rollback()
		}
	}()

	service := h.Service.WithTx(db)

	payload, err := mapper.CreateTEssayAnswerDtoToModel(
		input,
		userID,
	)
	if err != nil {
		return nil, err
	}

	data, err := service.CreateTEssayAnswer(
		payload,
		userID,
	)
	if err != nil {
		return nil, err
	}

	if err := db.Commit().Error; err != nil {
		return nil, err
	}

	committed = true

	return mapper.TEssayAnswerModelToResponseDto(data)
}

func (h *TEssayAnswerHandler) GetTEssayAnswersByEssayQuestionIDAndUserIDHandler(
	filter dto.TEssayAnswerFilterDto,
	essayQuestionID int64,
	userID int64,
) (*dto.TEssayAnswerResponseDto, error) {

	data, err := h.Service.GetTEssayAnswersByEssayQuestionIDAndUserID(
		essayQuestionID,
		userID,
	)
	if err != nil {
		return nil, err
	}

	return mapper.TEssayAnswerModelToResponseDto(data)
}
func (h *TEssayAnswerHandler) UpdateOwnTEssayAnswerHandler(
	id int64,
	userID int64,
	input *dto.TEssayAnswerUpdateDto,
) (*models.TEssayAnswer, error) {
	tx := h.Service.GetDB().Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	txService := h.Service.WithTx(tx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	data, err := txService.UpdateOwnEssayAnswer(id, userID, input.Answer)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return data, nil
}

func (h *TEssayAnswerHandler) ReviewEssayAnswerHandler(
	id int64,
	teacherID int64,
	isAdmin bool,
	input *dto.TEssayAnswerReviewDto,
) (*models.TEssayAnswer, error) {
	tx := h.Service.GetDB().Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	txService := h.Service.WithTx(tx)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	data, err := txService.ReviewEssayAnswer(id, teacherID, isAdmin, input.IsApprovedByTeacher, input.TeacherNotes)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return data, nil
}
