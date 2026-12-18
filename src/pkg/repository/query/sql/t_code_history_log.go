package sql

import (
	"jk-api/internal/config"
	"jk-api/internal/database/models"
	adapter "jk-api/pkg/repository/adapter/sql"
	"jk-api/pkg/repository/query/sql/builder"

	"gorm.io/gorm"
)

type tCodeHistoryLogRepository struct {
	db           *gorm.DB
	preloads     []string
	associations []string
	replacements map[string]interface{}
	joins        []string
	whereClauses []func(*gorm.DB) *gorm.DB
	order        string
	limit        *int
	cursor       *int
}

func NewTCodeHistoryLogRepository() adapter.TCodeHistoryLogRepository {
	return &tCodeHistoryLogRepository{db: config.DB}
}

func (repo *tCodeHistoryLogRepository) clone() *tCodeHistoryLogRepository {
	clone := *repo
	return &clone
}

func (repo *tCodeHistoryLogRepository) WithTx(tx *gorm.DB) adapter.TCodeHistoryLogRepository {
	clone := repo.clone()
	clone.db = tx
	return clone
}

func (repo *tCodeHistoryLogRepository) getQueryBuilder() *builder.QueryBuilder[models.TCodeHistoryLogs] {
	qb := builder.NewQueryBuilder[models.TCodeHistoryLogs](repo.db).
		WithPreloads(repo.preloads...).
		WithAssociations(repo.associations...).
		WithReplacements(repo.replacements).
		WithJoins(repo.joins...).
		WithOrder(repo.order)
	for _, w := range repo.whereClauses {
		qb = qb.WithWhere(w)
	}
	if repo.limit != nil {
		qb = qb.WithLimit(*repo.limit)
	}
	if repo.cursor != nil {
		qb = qb.WithCursor(*repo.cursor)
	}
	return qb
}

func (repo *tCodeHistoryLogRepository) FindByUserIDAndCodeQuestionID(userID, codeQuestionID int64) ([]models.TCodeHistoryLogs, error) {
	return repo.getQueryBuilder().
		WithWhere(func(db *gorm.DB) *gorm.DB {
			return db.Where("user_id = ? AND code_question_id = ?", userID, codeQuestionID)
		}).
		WithOrder("id ASC").
		FindAll()
}
