package services

import (
	"jk-api/api/http/controllers/v1/dto"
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
