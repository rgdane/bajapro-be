package services

import (
	"errors"

	"jk-api/internal/config"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/gorm_err"
	"jk-api/pkg/repository/adapter/sql"

	"gorm.io/gorm"
)

var ErrEssayAnswerForbidden = errors.New("jawaban bukan milik siswa di kelas Anda")

type TEssayAnswerService interface {
	WithTx(tx *gorm.DB) TEssayAnswerService
	GetTEssayAnswersByEssayQuestionIDAndUserID(essayQuestionID, userID int64) (*models.TEssayAnswer, error)
	CreateTEssayAnswer(data *models.TEssayAnswer, userID int64) (*models.TEssayAnswer, error)
	UpdateOwnEssayAnswer(answerID, userID int64, answer string) (*models.TEssayAnswer, error)
	ReviewEssayAnswer(answerID, teacherID int64, isAdmin bool, isApproved bool, notes string) (*models.TEssayAnswer, error)
	GetDB() *gorm.DB
}

type tEssayAnswerService struct {
	repo sql.TEssayAnswerRepository
	tx   *gorm.DB
}

func NewTEssayAnswerService(repo sql.TEssayAnswerRepository) TEssayAnswerService {
	return &tEssayAnswerService{repo: repo}
}

func (s *tEssayAnswerService) WithTx(tx *gorm.DB) TEssayAnswerService {
	return &tEssayAnswerService{
		repo: s.repo.WithTx(tx),
		tx:   tx,
	}
}

func (s *tEssayAnswerService) GetDB() *gorm.DB {
	if s.tx != nil {
		return s.tx
	}
	return config.DB
}

func (s *tEssayAnswerService) GetTEssayAnswersByEssayQuestionIDAndUserID(essayQuestionID, userID int64) (*models.TEssayAnswer, error) {
	data, err := s.repo.FindTEssayAnswersByEssayQuestionIDAndUserID(essayQuestionID, userID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return data, nil
}

func (s *tEssayAnswerService) CreateTEssayAnswer(data *models.TEssayAnswer, userID int64) (*models.TEssayAnswer, error) {
	data, err := s.repo.CreateTEssayAnswer(data)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return data, nil
}

func (s *tEssayAnswerService) UpdateOwnEssayAnswer(answerID, userID int64, answer string) (*models.TEssayAnswer, error) {
	data, err := s.repo.FindTEssayAnswerByID(answerID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	if data.UserID != userID {
		return nil, gorm.ErrInvalidData
	}
	data.Answer = answer
	data.IsApprovedByTeacher = false
	data.TeacherNotes = ""
	updated, err := s.repo.UpdateTEssayAnswerByID(data)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return updated, nil
}

func (s *tEssayAnswerService) ReviewEssayAnswer(answerID, teacherID int64, isAdmin bool, isApproved bool, notes string) (*models.TEssayAnswer, error) {
	data, err := s.repo.FindTEssayAnswerByID(answerID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}

	if !isAdmin {
		var count int64
		if err := s.GetDB().Raw(`
			SELECT COUNT(*)
			FROM users u
			INNER JOIN m_class c ON c.id = u.class_id
			WHERE u.id = ?
			  AND c.teacher_id = ?
			  AND u.deleted_at IS NULL
			  AND c.deleted_at IS NULL
		`, data.UserID, teacherID).Scan(&count).Error; err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, ErrEssayAnswerForbidden
		}
	}

	data.IsApprovedByTeacher = isApproved
	data.TeacherNotes = notes
	updated, err := s.repo.UpdateTEssayAnswerByID(data)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return updated, nil
}




