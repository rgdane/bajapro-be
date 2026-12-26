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

func newCodeQuestionReadApp(codeSvc services.TCodeQuestionService, courseSvc services.ClassCourseService, role string) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler:   handlers.NewMClassCourseHandler(courseSvc),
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
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "student")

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
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "admin")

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
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "student")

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
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "admin")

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

func simpleAnswerKeyQuestion() *models.CodeQuestion {
	return &models.CodeQuestion{
		ID:           5,
		CodeQuestion: "soal",
		SolutionCode: "secret-solution",
		EssayQuestions: []models.EssayQuestion{
			{ID: 1, EssayQuestion: "essay", Answer: "answer-key", Answer2: "answer-2", Answer3: "answer-3", Answer4: "answer-4"},
		},
		CodeAnswers:     []models.TCodeAnswer{{ID: 2, ExploringScore: 100}},
		CodeHistoryLogs: []models.TCodeHistoryLogs{{ID: 3, Message: "log"}},
	}
}

func assertNoStudentAnswerKeys(t *testing.T, body any) {
	t.Helper()

	var walk func(node any)
	walk = func(node any) {
		switch value := node.(type) {
		case map[string]any:
			for key, child := range value {
				switch key {
				case "solution_code":
					if text, _ := child.(string); text != "" {
						t.Fatalf("student response leaked solution_code = %q", text)
					}
				case "answer", "answer_2", "answer_3", "answer_4",
					"essay_questions", "code_answers", "code_history_logs":
					if child != nil {
						t.Fatalf("student response leaked %q = %v", key, child)
					}
				}
				walk(child)
			}
		case []any:
			for _, child := range value {
				walk(child)
			}
		}
	}
	walk(body)
}

func TestStudentCodeQuestionReadsHideAnswerKeys(t *testing.T) {
	question := simpleAnswerKeyQuestion()
	code := &fakeGuardTCodeQuestionSvc{
		courseID:      7,
		codeQuestion:  question,
		codeQuestions: []models.CodeQuestion{*question},
	}
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "student")

	for _, path := range []string{"/code_questions/5", "/code_questions/sub_lesson/3"} {
		t.Run(path, func(t *testing.T) {
			resp, err := app.Test(httptest.NewRequest("GET", path, nil))
			if err != nil {
				t.Fatalf("app.Test() error = %v", err)
			}
			if resp.StatusCode != fiber.StatusOK {
				t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
			}

			var body any
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode error = %v", err)
			}
			assertNoStudentAnswerKeys(t, body)
		})
	}

	if question.SolutionCode != "secret-solution" ||
		len(question.EssayQuestions) != 1 ||
		len(question.CodeAnswers) != 1 ||
		len(question.CodeHistoryLogs) != 1 {
		t.Fatal("controller must not mutate the shared code question model")
	}
}

func TestGetTCodeQuestionByIDStudentUnmappedForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID:     7,
		codeQuestion: &models.CodeQuestion{ID: 5, CodeQuestion: "soal"},
	}
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: false}, "student")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/5", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}

func TestGetTCodeQuestionsBySubLessonStudentUnmappedForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID: 7,
		codeQuestions: []models.CodeQuestion{
			{ID: 5, CodeQuestion: "soal"},
		},
	}
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: false}, "student")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/sub_lesson/3", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}

func TestGetTCodeQuestionByIDMissingRoleForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		codeQuestion: &models.CodeQuestion{ID: 5, CodeQuestion: "soal", SolutionCode: "sol"},
	}
	app := newCodeQuestionReadApp(code, &fakeGuardClassCourseSvc{studentOK: true}, "")

	resp, err := app.Test(httptest.NewRequest("GET", "/code_questions/5", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
}
