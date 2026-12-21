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
	if db.Error != nil {
		return nil, db.Error
	}

	service := h.Service.WithTx(db)
	var data *models.TEssayAnswer

	err := finishTx(func() error {
		payload, err := mapper.CreateTEssayAnswerDtoToModel(input, userID)
		if err != nil {
			return err
		}

		data, err = service.CreateTEssayAnswer(payload, userID)
		return err
	}, func() error {
		return db.Commit().Error
	}, func() {
		db.Rollback()
	})
	if err != nil {
		return nil, err
	}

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
) (*dto.TEssayAnswerResponseDto, error) {
	tx := h.Service.GetDB().Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	txService := h.Service.WithTx(tx)
	var data *models.TEssayAnswer

	err := finishTx(func() error {
		var err error
		data, err = txService.UpdateOwnEssayAnswer(id, userID, input.Answer)
		return err
	}, func() error {
		return tx.Commit().Error
	}, func() {
		tx.Rollback()
	})
	if err != nil {
		return nil, err
	}

	return mapper.TEssayAnswerModelToResponseDto(data)
}

func (h *TEssayAnswerHandler) ReviewEssayAnswerHandler(
	id int64,
	teacherID int64,
	isAdmin bool,
	input *dto.TEssayAnswerReviewDto,
) (*dto.TEssayAnswerResponseDto, error) {
	tx := h.Service.GetDB().Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	txService := h.Service.WithTx(tx)
	var data *models.TEssayAnswer

	err := finishTx(func() error {
		var err error
		data, err = txService.ReviewEssayAnswer(id, teacherID, isAdmin, input.IsApprovedByTeacher, input.TeacherNotes)
		return err
	}, func() error {
		return tx.Commit().Error
	}, func() {
		tx.Rollback()
	})
	if err != nil {
		return nil, err
	}

	return mapper.TEssayAnswerModelToResponseDto(data)
}
