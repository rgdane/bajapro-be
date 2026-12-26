package controllers

import (
	"bytes"
	"errors"
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/internal/container"
	"jk-api/pkg/services/v1"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

var _ services.ClassCourseService = (*fakeGuardClassCourseSvc)(nil)
var _ services.TCodeQuestionService = (*fakeGuardTCodeQuestionSvc)(nil)
var _ services.MMaterialService = (*fakeGuardMaterialSvc)(nil)

type fakeGuardClassCourseSvc struct {
	services.ClassCourseService
	studentOK    bool
	studentErr   error
	enrollErr    error
	enrollCalled bool
	lastUserID   int64
	lastCourseID int64
	studentCalls int
}

func (f *fakeGuardClassCourseSvc) IsCourseAccessibleToStudent(userID, courseID int64) (bool, error) {
	f.studentCalls++
	f.lastUserID = userID
	f.lastCourseID = courseID
	return f.studentOK, f.studentErr
}

func (f *fakeGuardClassCourseSvc) EnsureStudentEnrolled(userID, courseID int64) error {
	f.enrollCalled = true
	return f.enrollErr
}

type fakeGuardTCodeQuestionSvc struct {
	services.TCodeQuestionService
	courseID     int64
	courseErr    error
	runResult    *dto.CodeTestRunResponseDto
	runErr       error
	runCalled    bool
	submitCalled bool
}

func (f *fakeGuardTCodeQuestionSvc) GetCourseIDByCodeQuestionID(id int64) (int64, error) {
	return f.courseID, f.courseErr
}

func (f *fakeGuardTCodeQuestionSvc) RunCodeTest(input *dto.CodeTestRunDto) (*dto.CodeTestRunResponseDto, error) {
	f.runCalled = true
	return f.runResult, f.runErr
}

func (f *fakeGuardTCodeQuestionSvc) SubmitCodeTest(userID int64, input *dto.SubmitCodeTestDto) (*dto.SubmitCodeTestResponseDto, error) {
	f.submitCalled = true
	return &dto.SubmitCodeTestResponseDto{Success: true}, nil
}

type fakeGuardMaterialSvc struct {
	services.MMaterialService
	tree   []dto.CourseMaterialTreeResponseDto
	err    error
	called bool
}

func (f *fakeGuardMaterialSvc) GetCourseMaterialTree(courseID, levelID int64) ([]dto.CourseMaterialTreeResponseDto, error) {
	f.called = true
	return f.tree, f.err
}

func newMaterialGuardApp(courseSvc services.ClassCourseService, materialSvc services.MMaterialService, role string, userID int64) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler: handlers.NewMClassCourseHandler(courseSvc),
		MMaterialHandler:   handlers.NewMMaterialHandler(materialSvc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("role", role)
		c.Locals("user_id", userID)
		return c.Next()
	})
	app.Get("/materials/tree", GetCourseMaterialTree(cn))
	return app
}

func newCodeQuestionGuardApp(courseSvc services.ClassCourseService, codeSvc services.TCodeQuestionService, role string, userID int64) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler:   handlers.NewMClassCourseHandler(courseSvc),
		TCodeQuestionHandler: handlers.NewTCodeQuestionHandler(codeSvc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("role", role)
		c.Locals("user_id", userID)
		return c.Next()
	})
	app.Post("/code_questions/:questionID/run", RunCodeTest(cn))
	app.Post("/code_questions/:questionID/submit", SubmitCodeTest(cn))
	return app
}

func TestGetCourseMaterialTreeStudentUnmappedForbidden(t *testing.T) {
	course := &fakeGuardClassCourseSvc{studentOK: false}
	material := &fakeGuardMaterialSvc{}
	app := newMaterialGuardApp(course, material, "student", 5)

	resp, err := app.Test(httptest.NewRequest("GET", "/materials/tree?courseId=99&levelId=1", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if material.called {
		t.Fatal("material tree must not be loaded for an unmapped course")
	}
	if course.enrollCalled {
		t.Fatal("EnsureStudentEnrolled must not run when access is denied")
	}
	if course.lastUserID != 5 || course.lastCourseID != 99 {
		t.Fatalf("access check args = (user %d, course %d), want (5,99)", course.lastUserID, course.lastCourseID)
	}
}

func TestGetCourseMaterialTreeStudentMappedAllowed(t *testing.T) {
	course := &fakeGuardClassCourseSvc{studentOK: true}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newMaterialGuardApp(course, material, "student", 5)

	resp, err := app.Test(httptest.NewRequest("GET", "/materials/tree?courseId=99&levelId=1", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !material.called {
		t.Fatal("material tree must be loaded when access is granted")
	}
	if !course.enrollCalled {
		t.Fatal("EnsureStudentEnrolled must run when access is granted")
	}
}

func TestGetCourseMaterialTreeStudentAccessErrorIs500(t *testing.T) {
	course := &fakeGuardClassCourseSvc{studentErr: errors.New("db down")}
	material := &fakeGuardMaterialSvc{}
	app := newMaterialGuardApp(course, material, "student", 5)

	resp, err := app.Test(httptest.NewRequest("GET", "/materials/tree?courseId=99&levelId=1", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusInternalServerError)
	}
	if material.called {
		t.Fatal("material tree must not be loaded when the access check errors")
	}
}

func TestGetCourseMaterialTreeTeacherBypassesGuard(t *testing.T) {
	course := &fakeGuardClassCourseSvc{studentOK: false}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newMaterialGuardApp(course, material, "teacher", 5)

	resp, err := app.Test(httptest.NewRequest("GET", "/materials/tree?courseId=99&levelId=1", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if course.studentCalls != 0 || course.enrollCalled {
		t.Fatal("teacher request must not run student access checks")
	}
}

func TestSubmitCodeTestStudentUnmappedForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: false}
	app := newCodeQuestionGuardApp(course, code, "student", 5)

	body := bytes.NewBufferString(`{"code_question_id":5,"sub_lesson_id":3,"course_id":7}`)
	req := httptest.NewRequest("POST", "/code_questions/5/submit", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if code.submitCalled {
		t.Fatal("SubmitCodeTest must not run for an unmapped course")
	}
	if course.enrollCalled {
		t.Fatal("EnsureStudentEnrolled must not run when access is denied")
	}
}

func TestSubmitCodeTestStudentCourseMismatchForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	app := newCodeQuestionGuardApp(course, code, "student", 5)

	body := bytes.NewBufferString(`{"code_question_id":5,"sub_lesson_id":3,"course_id":8}`)
	req := httptest.NewRequest("POST", "/code_questions/5/submit", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if code.submitCalled {
		t.Fatal("SubmitCodeTest must not run when course_id does not match the question course")
	}
	if course.studentCalls != 0 {
		t.Fatal("access check must not run when course_id is mismatched")
	}
}

func TestRunCodeTestStudentUnmappedForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: false}
	app := newCodeQuestionGuardApp(course, code, "student", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"student@example.com"}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if code.runCalled {
		t.Fatal("RunCodeTest must not run for an unmapped course")
	}
}

func TestRunCodeTestStudentMappedAllowed(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID:  7,
		runResult: &dto.CodeTestRunResponseDto{Success: true, QuestionID: 5},
	}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	app := newCodeQuestionGuardApp(course, code, "student", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"student@example.com"}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !code.runCalled {
		t.Fatal("RunCodeTest must run when access is granted")
	}
	if !course.enrollCalled {
		t.Fatal("EnsureStudentEnrolled must run before running code")
	}
}

func TestRunCodeTestTeacherBypassesGuard(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID:  7,
		runResult: &dto.CodeTestRunResponseDto{Success: true, QuestionID: 5},
	}
	course := &fakeGuardClassCourseSvc{studentOK: false}
	app := newCodeQuestionGuardApp(course, code, "teacher", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"teacher@example.com"}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !code.runCalled {
		t.Fatal("teacher RunCodeTest must run")
	}
	if course.studentCalls != 0 || course.enrollCalled {
		t.Fatal("teacher request must not run student access checks")
	}
}
