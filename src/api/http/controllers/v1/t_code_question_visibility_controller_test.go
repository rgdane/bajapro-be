package controllers

import (
	"encoding/json"
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/internal/container"
	"jk-api/internal/database/models"
	"jk-api/pkg/services/v1"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func newCodeQuestionReadApp(codeSvc services.TCodeQuestionService, role string) *fiber.App {
	cn := &container.AppContainer{
		TCodeQuestionHandler: handlers.NewTCodeQuestionHandler(codeSvc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if role != "" {
			c.Locals("role", role)
		}
		return c.Next()
	})
	app.Get("/code_questions/sub_lesson/:subLessonID", GetTcodeQuestionsBySubLessonID(cn))
	app.Get("/code_questions/:id", GetTCodeQuestionByID(cn))
	return app
}

type codeQuestionResponseBody struct {
	Success bool `json:"success"`
	Data    struct {
		SolutionCode string `json:"solution_code"`
	} `json:"data"`
}

type codeQuestionListResponseBody struct {
	Success bool `json:"success"`
	Data    []struct {
		SolutionCode string `json:"solution_code"`
	} `json:"data"`
}

func TestGetTCodeQuestionByIDStudentHasNoSolutionCode(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestion: &models.CodeQuestion{ID: 5, CodeQuestion: "soal", SolutionCode: "public class Main {}"},
	}
	app := newCodeQuestionReadApp(code, "student")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/5", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var body codeQuestionResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if body.Data.SolutionCode != "" {
		t.Fatalf("student solution_code = %q, want empty", body.Data.SolutionCode)
	}
	if code.codeQuestion.SolutionCode != "public class Main {}" {
		t.Fatal("controller must not mutate the shared code question model")
	}
}

func TestGetTCodeQuestionByIDAdminKeepsSolutionCode(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestion: &models.CodeQuestion{ID: 5, CodeQuestion: "soal", SolutionCode: "public class Main {}"},
	}
	app := newCodeQuestionReadApp(code, "admin")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/5", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var body codeQuestionResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if body.Data.SolutionCode != "public class Main {}" {
		t.Fatalf("admin solution_code = %q, want %q", body.Data.SolutionCode, "public class Main {}")
	}
}

func TestGetTCodeQuestionsBySubLessonStudentHasNoSolutionCode(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestions: []models.CodeQuestion{
			{ID: 5, CodeQuestion: "soal", SolutionCode: "public class Main {}"},
			{ID: 6, CodeQuestion: "soal 2", SolutionCode: "class Other {}"},
		},
	}
	app := newCodeQuestionReadApp(code, "student")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/sub_lesson/3", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var body codeQuestionListResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if len(body.Data) != 2 {
		t.Fatalf("len(data) = %d, want 2", len(body.Data))
	}
	for i, item := range body.Data {
		if item.SolutionCode != "" {
			t.Fatalf("student data[%d].solution_code = %q, want empty", i, item.SolutionCode)
		}
	}
}

func TestGetTCodeQuestionsBySubLessonAdminKeepsSolutionCode(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestions: []models.CodeQuestion{
			{ID: 5, CodeQuestion: "soal", SolutionCode: "public class Main {}"},
		},
	}
	app := newCodeQuestionReadApp(code, "admin")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/sub_lesson/3", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var body codeQuestionListResponseBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].SolutionCode != "public class Main {}" {
		t.Fatalf("admin data = %+v, want solution code preserved", body.Data)
	}
}

func TestGetTCodeQuestionByIDMissingRoleForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestion: &models.CodeQuestion{ID: 5, CodeQuestion: "soal", SolutionCode: "sol"},
	}
	app := newCodeQuestionReadApp(code, "")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/5", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}
