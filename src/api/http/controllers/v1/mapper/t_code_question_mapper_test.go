package mapper

import (
	"jk-api/api/http/controllers/v1/dto"
	"testing"
)

func TestCreateTCodeQuestionDtoToModelMapsSolutionCode(t *testing.T) {
	input := &dto.TCodeQuestionCreateDto{
		SubLessonID:  7,
		CodeQuestion: "soal coding",
		Score:        30,
		SolutionCode: "public class Main {}",
	}

	got, err := CreateTCodeQuestionDtoToModel(input)
	if err != nil {
		t.Fatalf("CreateTCodeQuestionDtoToModel() error = %v", err)
	}
	if got.SolutionCode != input.SolutionCode {
		t.Fatalf("SolutionCode = %q, want %q", got.SolutionCode, input.SolutionCode)
	}
	if got.CodeQuestion != input.CodeQuestion || got.SubLessonID != input.SubLessonID {
		t.Fatalf("non-solution fields changed: %+v", got)
	}
}

func TestUpdateTCodeQuestionDtoToModelMapsSolutionCode(t *testing.T) {
	solution := "public class Main {}"
	payload, err := UpdateTCodeQuestionDtoToModel(&dto.TCodeQuestionUpdateDto{
		SolutionCode: &solution,
	})
	if err != nil {
		t.Fatalf("UpdateTCodeQuestionDtoToModel() error = %v", err)
	}
	got, ok := payload["solution_code"].(string)
	if !ok || got != solution {
		t.Fatalf("payload[\"solution_code\"] = %v, want %q", payload["solution_code"], solution)
	}
}

func TestUpdateTCodeQuestionDtoToModelOmitsNilSolutionCode(t *testing.T) {
	payload, err := UpdateTCodeQuestionDtoToModel(&dto.TCodeQuestionUpdateDto{})
	if err != nil {
		t.Fatalf("UpdateTCodeQuestionDtoToModel() error = %v", err)
	}
	if _, ok := payload["solution_code"]; ok {
		t.Fatal("payload must not contain solution_code when the DTO field is nil")
	}
}
