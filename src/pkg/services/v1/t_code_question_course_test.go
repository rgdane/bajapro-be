package services

import (
	"errors"
	"jk-api/internal/database/models"
	adapter "jk-api/pkg/repository/adapter/sql"
	"testing"
)

type fakeCodeQuestionRepo struct {
	adapter.TCodeQuestionRepository
	question          *models.CodeQuestion
	subLessonCourseID int64
	err               error
}

func (r fakeCodeQuestionRepo) FindTCodeQuestionByID(id int64) (*models.CodeQuestion, error) {
	return r.question, r.err
}

func (r fakeCodeQuestionRepo) FindCourseIDBySubLessonID(subLessonID int64) (int64, error) {
	return r.subLessonCourseID, r.err
}

func TestGetCourseIDByCodeQuestionIDReturnsLessonCourse(t *testing.T) {
	repo := fakeCodeQuestionRepo{
		question: &models.CodeQuestion{
			ID: 7,
			SubLesson: &models.MSubLesson{
				ID:     3,
				Lesson: &models.MLesson{ID: 2, CourseID: 99},
			},
		},
	}
	svc := NewTCodeQuestionService(repo, nil, nil, nil, nil, nil, nil, nil)

	got, err := svc.GetCourseIDByCodeQuestionID(7)
	if err != nil {
		t.Fatalf("GetCourseIDByCodeQuestionID() error = %v, want nil", err)
	}
	if got != 99 {
		t.Fatalf("GetCourseIDByCodeQuestionID() = %d, want 99", got)
	}
}

func TestGetCourseIDBySubLessonIDReturnsRepoCourse(t *testing.T) {
	svc := NewTCodeQuestionService(fakeCodeQuestionRepo{subLessonCourseID: 42}, nil, nil, nil, nil, nil, nil, nil)

	got, err := svc.GetCourseIDBySubLessonID(3)
	if err != nil {
		t.Fatalf("GetCourseIDBySubLessonID() error = %v, want nil", err)
	}
	if got != 42 {
		t.Fatalf("GetCourseIDBySubLessonID() = %d, want 42", got)
	}
}

func TestGetCourseIDBySubLessonIDPropagatesRepoError(t *testing.T) {
	want := errors.New("boom")
	svc := NewTCodeQuestionService(fakeCodeQuestionRepo{err: want}, nil, nil, nil, nil, nil, nil, nil)

	if _, err := svc.GetCourseIDBySubLessonID(3); !errors.Is(err, want) {
		t.Fatalf("GetCourseIDBySubLessonID() error = %v, want %v", err, want)
	}
}

func TestGetCourseIDByCodeQuestionIDMissingRelation(t *testing.T) {
	tests := []struct {
		name     string
		question *models.CodeQuestion
	}{
		{name: "nil sub lesson", question: &models.CodeQuestion{ID: 7}},
		{name: "nil lesson", question: &models.CodeQuestion{ID: 7, SubLesson: &models.MSubLesson{ID: 3}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewTCodeQuestionService(fakeCodeQuestionRepo{question: tt.question}, nil, nil, nil, nil, nil, nil, nil)
			if _, err := svc.GetCourseIDByCodeQuestionID(7); err == nil {
				t.Fatal("GetCourseIDByCodeQuestionID() error = nil, want error")
			}
		})
	}
}

func TestGetCourseIDByCodeQuestionIDPropagatesRepoError(t *testing.T) {
	want := errors.New("boom")
	svc := NewTCodeQuestionService(fakeCodeQuestionRepo{err: want}, nil, nil, nil, nil, nil, nil, nil)

	if _, err := svc.GetCourseIDByCodeQuestionID(7); !errors.Is(err, want) {
		t.Fatalf("GetCourseIDByCodeQuestionID() error = %v, want %v", err, want)
	}
}
