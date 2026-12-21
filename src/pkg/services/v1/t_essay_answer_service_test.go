package services

import (
	"errors"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/pkg/repository/adapter/sql"
	"testing"
)

type ownedEssayAnswerRepo struct {
	sql.TEssayAnswerRepository
}

func (r ownedEssayAnswerRepo) FindTEssayAnswerByID(id int64) (*models.TEssayAnswer, error) {
	return &models.TEssayAnswer{ID: id, UserID: 2}, nil
}

func TestUpdateOwnEssayAnswerRejectsNotOwnedAnswer(t *testing.T) {
	service := NewTEssayAnswerService(ownedEssayAnswerRepo{})

	_, err := service.UpdateOwnEssayAnswer(1, 1, "answer")
	if !errors.Is(err, domain_err.ErrAksesDitolak) {
		t.Fatalf("UpdateOwnEssayAnswer() error = %v, want %v", err, domain_err.ErrAksesDitolak)
	}
}
