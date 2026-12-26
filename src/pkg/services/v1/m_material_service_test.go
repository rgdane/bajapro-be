package services

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/internal/database/models"
	adapter "jk-api/pkg/repository/adapter/sql"
	"testing"
)

func TestApplyAnswerVisibility(t *testing.T) {
	tests := []struct {
		name           string
		includeAnswers bool
		wantAnswer     string
		wantAnswer2    string
		wantAnswer3    string
		wantAnswer4    string
	}{
		{
			name:           "hide answers for student payload",
			includeAnswers: false,
			wantAnswer:     "",
			wantAnswer2:    "",
			wantAnswer3:    "",
			wantAnswer4:    "",
		},
		{
			name:           "keep answers for teacher payload",
			includeAnswers: true,
			wantAnswer:     "a1",
			wantAnswer2:    "a2",
			wantAnswer3:    "a3",
			wantAnswer4:    "a4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responses := []dto.CourseEssayQuestionResponseDto{
				{
					ID:            1,
					EssayQuestion: "soal",
					Answer:        "a1",
					Answer2:       "a2",
					Answer3:       "a3",
					Answer4:       "a4",
				},
			}

			applyAnswerVisibility(tt.includeAnswers, responses)

			got := responses[0]
			if got.Answer != tt.wantAnswer ||
				got.Answer2 != tt.wantAnswer2 ||
				got.Answer3 != tt.wantAnswer3 ||
				got.Answer4 != tt.wantAnswer4 {
				t.Fatalf(
					"answers = (%q,%q,%q,%q), want (%q,%q,%q,%q)",
					got.Answer, got.Answer2, got.Answer3, got.Answer4,
					tt.wantAnswer, tt.wantAnswer2, tt.wantAnswer3, tt.wantAnswer4,
				)
			}
			if got.ID != 1 || got.EssayQuestion != "soal" {
				t.Fatalf("non-answer fields changed: %+v", got)
			}
		})
	}
}

func TestApplyCodeSolutionVisibility(t *testing.T) {
	tests := []struct {
		name           string
		includeAnswers bool
		wantSolution   string
	}{
		{
			name:           "hide solution for student payload",
			includeAnswers: false,
			wantSolution:   "",
		},
		{
			name:           "keep solution for teacher payload",
			includeAnswers: true,
			wantSolution:   "public class Main {}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &dto.CourseCodeQuestionResponseDto{
				ID:           1,
				CodeQuestion: "soal",
				SolutionCode: "public class Main {}",
			}

			applyCodeSolutionVisibility(tt.includeAnswers, response)

			if response.SolutionCode != tt.wantSolution {
				t.Fatalf("SolutionCode = %q, want %q", response.SolutionCode, tt.wantSolution)
			}
			if response.ID != 1 || response.CodeQuestion != "soal" {
				t.Fatalf("non-solution fields changed: %+v", response)
			}
		})
	}
}

type fakeTreeLessonRepo struct {
	adapter.MLessonRepository
	lessons []models.MLesson
	err     error
}

func (f fakeTreeLessonRepo) FindCourseMaterialTree(courseID, levelID int64) ([]models.MLesson, error) {
	return f.lessons, f.err
}

type fakeTreeEssayRepo struct {
	adapter.EssayQuestionRepository
	questions []models.EssayQuestion
	err       error
}

func (f fakeTreeEssayRepo) FindActiveEssayQuestions() ([]models.EssayQuestion, error) {
	return f.questions, f.err
}

func newTreeWithSolution() []models.MLesson {
	return []models.MLesson{
		{
			ID:       1,
			CourseID: 2,
			LevelID:  3,
			Title:    "Lesson",
			SubLessons: []models.MSubLesson{
				{
					ID:       10,
					LessonID: 1,
					Title:    "Sub",
					CodeQuestions: []models.CodeQuestion{
						{
							ID:           20,
							SubLessonID:  10,
							CodeQuestion: "soal",
							SolutionCode: "public class Main {}",
						},
					},
				},
			},
		},
	}
}

func TestGetCourseMaterialTreeSolutionCodeVisibility(t *testing.T) {
	tests := []struct {
		name           string
		includeAnswers bool
		wantSolution   string
	}{
		{
			name:           "student tree has no solution code",
			includeAnswers: false,
			wantSolution:   "",
		},
		{
			name:           "teacher tree has solution code",
			includeAnswers: true,
			wantSolution:   "public class Main {}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewMMaterialService(
				nil,
				fakeTreeLessonRepo{lessons: newTreeWithSolution()},
				fakeTreeEssayRepo{},
			)

			tree, err := svc.GetCourseMaterialTree(2, 3, tt.includeAnswers)
			if err != nil {
				t.Fatalf("GetCourseMaterialTree() error = %v", err)
			}
			if len(tree) != 1 || len(tree[0].SubLessons) != 1 {
				t.Fatalf("unexpected tree shape: %+v", tree)
			}
			codeQuestion := tree[0].SubLessons[0].CodeQuestion
			if codeQuestion == nil {
				t.Fatal("code question is nil")
			}
			if codeQuestion.SolutionCode != tt.wantSolution {
				t.Fatalf("SolutionCode = %q, want %q", codeQuestion.SolutionCode, tt.wantSolution)
			}
			if codeQuestion.CodeQuestion != "soal" {
				t.Fatalf("CodeQuestion = %q, want %q", codeQuestion.CodeQuestion, "soal")
			}
		})
	}
}
