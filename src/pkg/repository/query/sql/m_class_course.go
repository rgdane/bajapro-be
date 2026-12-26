package sql

import (
	"time"

	"jk-api/internal/config"
	"jk-api/internal/database/models"
	adapter "jk-api/pkg/repository/adapter/sql"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type classCourseRepository struct {
	db *gorm.DB
}

func NewClassCourseRepository() adapter.ClassCourseRepository {
	return &classCourseRepository{db: config.DB}
}

func (repo *classCourseRepository) WithTx(tx *gorm.DB) adapter.ClassCourseRepository {
	clone := *repo
	clone.db = tx
	return &clone
}

func (repo *classCourseRepository) ListByClassID(classID int64) ([]models.MClassCourse, error) {
	var rows []models.MClassCourse
	err := repo.db.
		Where("class_id = ? AND isactive = true", classID).
		Order("course_id ASC").
		Find(&rows).Error
	return rows, err
}

func (repo *classCourseRepository) Exists(classID, courseID int64) (bool, error) {
	var count int64
	err := repo.db.
		Model(&models.MClassCourse{}).
		Where("class_id = ? AND course_id = ?", classID, courseID).
		Count(&count).Error
	return count > 0, err
}

func (repo *classCourseRepository) ExistsCourseInSchool(courseID, schoolID int64) (bool, error) {
	var count int64
	err := repo.db.
		Table("m_class_course AS cc").
		Joins("JOIN m_class c ON c.id = cc.class_id").
		Where("cc.course_id = ? AND c.school_id = ? AND cc.isactive = true AND c.isactive = true AND c.deleted_at IS NULL", courseID, schoolID).
		Count(&count).Error
	return count > 0, err
}

func (repo *classCourseRepository) Upsert(classID, courseID int64, active bool) error {
	now := time.Now()
	row := map[string]interface{}{
		"class_id":   classID,
		"course_id":  courseID,
		"isactive":   active,
		"created_at": now,
		"updated_at": now,
	}

	return repo.db.
		Model(&models.MClassCourse{}).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "class_id"}, {Name: "course_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"isactive", "updated_at"}),
		}).
		Create(row).Error
}

func (repo *classCourseRepository) ListStudentIDsByClassID(classID int64) ([]int64, error) {
	var ids []int64
	err := repo.db.
		Model(&models.User{}).
		Where("class_id = ? AND role = ?", classID, models.RoleStudent).
		Order("id ASC").
		Pluck("id", &ids).Error
	return ids, err
}

func (repo *classCourseRepository) SetStudentCourseActive(userID, courseID int64, active bool) error {
	assignments := studentCourseAccessAssignments(active)
	result := repo.db.
		Model(&models.TStudentCourse{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Updates(assignments)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}

	values := map[string]interface{}{
		"user_id":    userID,
		"course_id":  courseID,
		"isactive":   assignments["isactive"],
		"deleted_at": assignments["deleted_at"],
		"created_at": time.Now(),
		"updated_at": assignments["updated_at"],
	}
	return repo.db.
		Model(&models.TStudentCourse{}).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "course_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"isactive", "deleted_at", "updated_at"}),
		}).
		Create(values).Error
}

func studentCourseAccessAssignments(active bool) map[string]interface{} {
	now := time.Now()
	assignments := map[string]interface{}{
		"isactive":   active,
		"deleted_at": nil,
		"updated_at": now,
	}
	if !active {
		assignments["deleted_at"] = &now
	}
	return assignments
}
