package services

import (
	"errors"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/pkg/repository/adapter/sql"
	"testing"

	"gorm.io/gorm"
)

type reportCourseRepo struct {
	sql.MCourseRepository
}

func (r reportCourseRepo) FindMCourseByID(id int64) (*models.MCourse, error) {
	return &models.MCourse{ID: id}, nil
}

type reportSubLessonRepo struct {
	sql.MSubLessonRepository
}

func (r reportSubLessonRepo) FindMSubLessonByID(id int64) (*models.MSubLesson, error) {
	return &models.MSubLesson{ID: id, LessonID: 10}, nil
}

type reportLessonRepo struct {
	sql.MLessonRepository
	courseID int64
}

func (r reportLessonRepo) FindMLessonByID(id int64) (*models.MLesson, error) {
	return &models.MLesson{ID: id, CourseID: r.courseID}, nil
}

type reportEnrollmentRepo struct {
	sql.TStudentCourseRepository
	enrolled bool
}

func (r reportEnrollmentRepo) FindByUserIDAndCourseID(
	userID int64,
	courseID int64,
) (*models.TStudentCourse, error) {
	if !r.enrolled {
		return nil, gorm.ErrRecordNotFound
	}
	return &models.TStudentCourse{UserID: userID, CourseID: courseID}, nil
}

func TestGetSubLessonReportRejectsUnauthorizedAccess(t *testing.T) {
	tests := []struct {
		name           string
		lessonCourseID int64
		enrolled       bool
	}{
		{name: "not enrolled", lessonCourseID: 1, enrolled: false},
		{name: "course mismatch", lessonCourseID: 2, enrolled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewTStudentCourseService(
				reportEnrollmentRepo{enrolled: tt.enrolled},
				reportSubLessonRepo{},
				nil,
				nil,
				reportLessonRepo{courseID: tt.lessonCourseID},
				nil,
				reportCourseRepo{},
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
			)

			_, err := service.GetSubLessonReport(1, 1, 5)
			if !errors.Is(err, domain_err.ErrAksesDitolak) {
				t.Fatalf("GetSubLessonReport() error = %v, want %v", err, domain_err.ErrAksesDitolak)
			}
		})
	}
}

func TestCanViewSubLessonReport(t *testing.T) {
	tests := []struct {
		name           string
		lessonCourseID int64
		courseID       int64
		enrolled       bool
		want           bool
	}{
		{name: "course mismatch", lessonCourseID: 2, courseID: 1, enrolled: true, want: false},
		{name: "not enrolled", lessonCourseID: 1, courseID: 1, enrolled: false, want: false},
		{name: "allowed", lessonCourseID: 1, courseID: 1, enrolled: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canViewSubLessonReport(tt.lessonCourseID, tt.courseID, tt.enrolled); got != tt.want {
				t.Fatalf("canViewSubLessonReport() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterActiveEssayQuestionsForSubLesson(t *testing.T) {
	questions := []models.EssayQuestion{
		{ID: 1, SubLessonID: 10, IsActive: true},
		{ID: 2, SubLessonID: 11, IsActive: true},
		{ID: 3, SubLessonID: 0, CodeQuestionID: 7, IsActive: true},
		{ID: 4, SubLessonID: 0, CodeQuestionID: 8, IsActive: true},
	}

	got := filterActiveEssayQuestionsForSubLesson(questions, 10, 7)
	if len(got) != 2 {
		t.Fatalf("len() = %d, want 2", len(got))
	}
	if got[0].ID != 1 || got[1].ID != 3 {
		t.Fatalf("filtered IDs = %d,%d, want 1,3", got[0].ID, got[1].ID)
	}

	questions = []models.EssayQuestion{
		{ID: 5, SubLessonID: 11, CodeQuestionID: 7, IsActive: true},
	}
	got = filterActiveEssayQuestionsForSubLesson(questions, 10, 7)
	if len(got) != 0 {
		t.Fatalf("len() = %d, want 0 for mismatched sub lesson", len(got))
	}
}
