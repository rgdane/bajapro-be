package sql

import (
	"jk-api/internal/database/models"

	"gorm.io/gorm"
)

type TCodeHistoryLogRepository interface {
	WithTx(tx *gorm.DB) TCodeHistoryLogRepository
	FindByUserIDAndCodeQuestionID(userID, codeQuestionID int64) ([]models.TCodeHistoryLogs, error)
}
