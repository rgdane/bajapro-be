package sql

import (
	"jk-api/internal/database/models"

	"gorm.io/gorm"
)

type ClassCourseRepository interface {
	WithTx(tx *gorm.DB) ClassCourseRepository
	ListByClassID(classID int64) ([]models.MClassCourse, error)
	Exists(classID, courseID int64) (bool, error)
	ExistsCourseInSchool(courseID, schoolID int64) (bool, error)
	Upsert(classID, courseID int64, active bool) error
	ListStudentIDsByClassID(classID int64) ([]int64, error)
	SetStudentCourseActive(userID, courseID int64, active bool) error
}
