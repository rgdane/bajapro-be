package controllers

import (
	"bytes"
	"errors"
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/internal/container"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/internal/errors/gorm_err"
	"jk-api/pkg/services/v1"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

var _ services.ClassCourseService = (*fakeGuardClassCourseSvc)(nil)
var _ services.TCodeQuestionService = (*fakeGuardTCodeQuestionSvc)(nil)
var _ services.MMaterialService = (*fakeGuardMaterialSvc)(nil)
var _ services.UserService = (*fakeGuardUserSvc)(nil)

type fakeGuardClassCourseSvc struct {
	services.ClassCourseService
	studentOK         bool
	studentErr        error
	enrollErr         error
	enrollCalled      bool
	lastUserID        int64
	lastCourseID      int64
	studentCalls      int
	teacherOK         bool
	teacherErr        error
	teacherCalls      int
	teacherLastUserID int64
	teacherLastCourse int64
}

func (f *fakeGuardClassCourseSvc) IsCourseAccessibleToStudent(userID, courseID int64) (bool, error) {
	f.studentCalls++
	f.lastUserID = userID
	f.lastCourseID = courseID
	return f.studentOK, f.studentErr
}

func (f *fakeGuardClassCourseSvc) IsCourseAccessibleToTeacher(userID, courseID int64) (bool, error) {
	f.teacherCalls++
	f.teacherLastUserID = userID
	f.teacherLastCourse = courseID
	return f.teacherOK, f.teacherErr
}

func (f *fakeGuardClassCourseSvc) EnsureStudentEnrolled(userID, courseID int64) error {
	f.enrollCalled = true
	return f.enrollErr
}

type fakeGuardTCodeQuestionSvc struct {
	services.TCodeQuestionService
	courseID          int64
	courseErr         error
	runResult         *dto.CodeTestRunResponseDto
	runErr            error
	runCalled         bool
	submitCalled      bool
	lastCourseQueryID int64
	runQuestionID     int64
	runInput          *dto.CodeTestRunDto
	submitInput       *dto.SubmitCodeTestDto
	codeQuestion      *models.CodeQuestion
	codeQuestions     []models.CodeQuestion
	codeQuestionErr   error
}

func (f *fakeGuardTCodeQuestionSvc) GetCodeQuestionByID(id int64) (*models.CodeQuestion, error) {
	return f.codeQuestion, f.codeQuestionErr
}

func (f *fakeGuardTCodeQuestionSvc) GetCodeQuestionsBySubLessonID(subLessonID int64) ([]models.CodeQuestion, error) {
	return f.codeQuestions, f.codeQuestionErr
}

func (f *fakeGuardTCodeQuestionSvc) GetCourseIDByCodeQuestionID(id int64) (int64, error) {
	f.lastCourseQueryID = id
	return f.courseID, f.courseErr
}

func (f *fakeGuardTCodeQuestionSvc) GetCourseIDBySubLessonID(subLessonID int64) (int64, error) {
	return f.courseID, f.courseErr
}

func (f *fakeGuardTCodeQuestionSvc) RunCodeTest(input *dto.CodeTestRunDto) (*dto.CodeTestRunResponseDto, error) {
	f.runCalled = true
	f.runQuestionID = input.CodeQuestionID
	f.runInput = input
	return f.runResult, f.runErr
}

func (f *fakeGuardTCodeQuestionSvc) SubmitCodeTest(userID int64, input *dto.SubmitCodeTestDto) (*dto.SubmitCodeTestResponseDto, error) {
	f.submitCalled = true
	f.submitInput = input
	return &dto.SubmitCodeTestResponseDto{Success: true}, nil
}

type fakeGuardUserSvc struct {
	services.UserService
	user         *models.User
	err          error
	lookupCalled bool
	lastID       int64
}

func (f *fakeGuardUserSvc) GetUserByID(id int64, filter dto.UserFilterDto) (*models.User, error) {
	f.lookupCalled = true
	f.lastID = id
	return f.user, f.err
}

type fakeGuardMaterialSvc struct {
	services.MMaterialService
	tree           []dto.CourseMaterialTreeResponseDto
	err            error
	called         bool
	includeAnswers bool
	lastCourseID   int64
	lastLevelID    int64
}

func (f *fakeGuardMaterialSvc) GetCourseMaterialTree(courseID, levelID int64, includeAnswers bool) ([]dto.CourseMaterialTreeResponseDto, error) {
	f.called = true
	f.includeAnswers = includeAnswers
	f.lastCourseID = courseID
	f.lastLevelID = levelID
	return f.tree, f.err
}

func newMaterialGuardApp(courseSvc services.ClassCourseService, materialSvc services.MMaterialService, role string, userID int64) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler: handlers.NewMClassCourseHandler(courseSvc),
		MMaterialHandler:   handlers.NewMMaterialHandler(materialSvc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if role != "" {
			c.Locals("role", role)
		}
		c.Locals("user_id", userID)
		return c.Next()
	})
	app.Get("/materials/tree", GetCourseMaterialTree(cn))
	return app
}

func newCodeQuestionGuardApp(courseSvc services.ClassCourseService, codeSvc services.TCodeQuestionService, userSvc services.UserService, role string, userID int64) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler:   handlers.NewMClassCourseHandler(courseSvc),
		TCodeQuestionHandler: handlers.NewTCodeQuestionHandler(codeSvc),
		UserHandler:          handlers.NewUserHandler(userSvc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if role != "" {
			c.Locals("role", role)
		}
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
	if material.includeAnswers {
		t.Fatal("student material tree must not include answer keys")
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
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}, "student", 5)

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
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}, "student", 5)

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

func TestResolveStudentSubmitCourseID(t *testing.T) {
	tests := []struct {
		name      string
		derived   int64
		requested int64
		want      int64
		wantErr   bool
	}{
		{name: "zero uses server course", derived: 7, requested: 0, want: 7},
		{name: "negative uses server course", derived: 7, requested: -1, want: 7},
		{name: "matching course kept", derived: 7, requested: 7, want: 7},
		{name: "mismatched course rejected", derived: 7, requested: 8, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveStudentSubmitCourseID(tt.derived, tt.requested)
			if tt.wantErr {
				if !errors.Is(err, domain_err.ErrAksesDitolak) {
					t.Fatalf("error = %v, want %v", err, domain_err.ErrAksesDitolak)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if got != tt.want {
				t.Fatalf("course id = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunCodeTestStudentUnmappedForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: false}
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}, "student", 5)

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
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}, "student", 5)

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
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{}, "teacher", 5)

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

func TestGetCourseMaterialTreeMissingRoleForbidden(t *testing.T) {
	course := &fakeGuardClassCourseSvc{studentOK: true}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newMaterialGuardApp(course, material, "", 5)

	resp, err := app.Test(httptest.NewRequest("GET", "/materials/tree?courseId=99&levelId=1", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if material.called {
		t.Fatal("material tree must not load when the role local is missing")
	}
}

func TestSubmitCodeTestMissingRoleForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{}, "", 5)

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
		t.Fatal("SubmitCodeTest must not run when the role local is missing")
	}
}

func TestRunCodeTestMissingRoleForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	app := newCodeQuestionGuardApp(course, code, &fakeGuardUserSvc{}, "", 5)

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
		t.Fatal("RunCodeTest must not run when the role local is missing")
	}
}

func TestRunCodeTestGuardUsesPathQuestionIDOverBody(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: false}
	user := &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}
	app := newCodeQuestionGuardApp(course, code, user, "student", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"student@example.com","code_question_id":999}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if code.lastCourseQueryID != 5 {
		t.Fatalf("course resolved for question %d, want path id 5", code.lastCourseQueryID)
	}
	if code.runCalled {
		t.Fatal("RunCodeTest must not run when the path question is unmapped")
	}
	if user.lookupCalled {
		t.Fatal("user lookup must not run when access is denied")
	}
}

func TestRunCodeTestServiceReceivesPathQuestionID(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID:  7,
		runResult: &dto.CodeTestRunResponseDto{Success: true, QuestionID: 5},
	}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	user := &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "student@example.com"}}
	app := newCodeQuestionGuardApp(course, code, user, "student", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"student@example.com","code_question_id":999}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if code.lastCourseQueryID != 5 {
		t.Fatalf("course resolved for question %d, want path id 5", code.lastCourseQueryID)
	}
	if code.runQuestionID != 5 {
		t.Fatalf("service received question id %d, want path id 5", code.runQuestionID)
	}
}

func TestRunCodeTestForcesAuthenticatedUserEmail(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{
		courseID:  7,
		runResult: &dto.CodeTestRunResponseDto{Success: true, QuestionID: 5},
	}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	user := &fakeGuardUserSvc{user: &models.User{ID: 5, Email: "auth@example.com"}}
	app := newCodeQuestionGuardApp(course, code, user, "student", 5)

	body := bytes.NewBufferString(`{"code":"class Main {}","user":"attacker@example.com"}`)
	req := httptest.NewRequest("POST", "/code_questions/5/run", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !user.lookupCalled || user.lastID != 5 {
		t.Fatalf("user lookup = (called %v, id %d), want (true,5)", user.lookupCalled, user.lastID)
	}
	if code.runInput == nil || code.runInput.User != "auth@example.com" {
		t.Fatalf("service user = %v, want authenticated email auth@example.com", code.runInput)
	}
}

func TestRunCodeTestUserLookupNotFoundForbidden(t *testing.T) {
	code := &fakeGuardTCodeQuestionSvc{courseID: 7}
	course := &fakeGuardClassCourseSvc{studentOK: true}
	user := &fakeGuardUserSvc{err: gorm_err.ErrDataTidakDitemukan}
	app := newCodeQuestionGuardApp(course, code, user, "student", 5)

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
		t.Fatal("RunCodeTest must not run when the authenticated user cannot be loaded")
	}
}
