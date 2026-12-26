package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/internal/container"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/pkg/services/v1"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

var _ services.ClassCourseService = (*fakeClassCourseSvc)(nil)

type fakeClassCourseSvc struct {
	getIDs       []int64
	getErr       error
	setErr       error
	setCalled    bool
	setActorID   int64
	setIsAdmin   bool
	setClassID   int64
	setCourseIDs []int64
}

func (f *fakeClassCourseSvc) GetClassCourseIDs(classID int64) ([]int64, error) {
	return f.getIDs, f.getErr
}

func (f *fakeClassCourseSvc) SetClassCourses(actorID int64, isAdmin bool, classID int64, courseIDs []int64) error {
	f.setCalled = true
	f.setActorID = actorID
	f.setIsAdmin = isAdmin
	f.setClassID = classID
	f.setCourseIDs = courseIDs
	return f.setErr
}

func (f *fakeClassCourseSvc) IsCourseAccessibleToStudent(userID, courseID int64) (bool, error) {
	return false, nil
}

func (f *fakeClassCourseSvc) IsCourseAccessibleToTeacher(userID, courseID int64) (bool, error) {
	return false, nil
}

func (f *fakeClassCourseSvc) EnsureStudentEnrolled(userID, courseID int64) error {
	return nil
}

func newClassCourseTestApp(svc services.ClassCourseService, role string, schoolID, userID int64) *fiber.App {
	cn := &container.AppContainer{
		ClassCourseHandler: handlers.NewMClassCourseHandler(svc),
	}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("role", role)
		c.Locals("user_id", userID)
		if schoolID != 0 {
			c.Locals("school_id", schoolID)
		}
		return c.Next()
	})
	app.Get("/class/:id/courses", GetClassCourses(cn))
	app.Put("/class/:id/courses", SetClassCourses(cn))
	return app
}

func TestSetClassCoursesTeacherOtherSchoolForbidden(t *testing.T) {
	fake := &fakeClassCourseSvc{setErr: domain_err.ErrAksesDitolak}
	app := newClassCourseTestApp(fake, "teacher", 1, 10)

	req := httptest.NewRequest("PUT", "/class/5/courses", bytes.NewBufferString(`{"course_ids":[1,2]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if !fake.setCalled {
		t.Fatal("SetClassCourses not called")
	}
	if fake.setIsAdmin {
		t.Fatal("teacher request must not be admin")
	}
	if fake.setActorID != 10 || fake.setClassID != 5 {
		t.Fatalf("SetClassCourses args = (actor %d, class %d), want (10,5)", fake.setActorID, fake.setClassID)
	}
}

func TestSetClassCoursesAdminAllowed(t *testing.T) {
	fake := &fakeClassCourseSvc{}
	app := newClassCourseTestApp(fake, "admin", 0, 99)

	req := httptest.NewRequest("PUT", "/class/5/courses", bytes.NewBufferString(`{"course_ids":[1,2]}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !fake.setIsAdmin {
		t.Fatal("admin request must be admin")
	}

	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			ClassID   int64   `json:"class_id"`
			CourseIDs []int64 `json:"course_ids"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !payload.Success || payload.Data.ClassID != 5 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
	if len(payload.Data.CourseIDs) != 2 || payload.Data.CourseIDs[0] != 1 || payload.Data.CourseIDs[1] != 2 {
		t.Fatalf("course_ids = %v, want [1 2]", payload.Data.CourseIDs)
	}
}

func TestGetClassCoursesReturnsActiveIDs(t *testing.T) {
	fake := &fakeClassCourseSvc{getIDs: []int64{4, 8}}
	app := newClassCourseTestApp(fake, "admin", 0, 99)

	resp, err := app.Test(httptest.NewRequest("GET", "/class/7/courses", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			ClassID   int64   `json:"class_id"`
			CourseIDs []int64 `json:"course_ids"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.ClassID != 7 {
		t.Fatalf("class_id = %d, want 7", payload.Data.ClassID)
	}
	if len(payload.Data.CourseIDs) != 2 || payload.Data.CourseIDs[0] != 4 || payload.Data.CourseIDs[1] != 8 {
		t.Fatalf("course_ids = %v, want [4 8]", payload.Data.CourseIDs)
	}
}

func TestGetClassCoursesEmptyDoesNotPanic(t *testing.T) {
	fake := &fakeClassCourseSvc{getIDs: []int64{}}
	app := newClassCourseTestApp(fake, "admin", 0, 99)

	resp, err := app.Test(httptest.NewRequest("GET", "/class/7/courses", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestEnsureClassInTeacherSchoolAdminSkipsLookup(t *testing.T) {
	called := false
	err := ensureClassInTeacherSchool(requestScope{}, 5, func(int64) (*models.MClass, error) {
		called = true
		return nil, nil
	})
	if err != nil {
		t.Fatalf("ensureClassInTeacherSchool() error = %v, want nil", err)
	}
	if called {
		t.Fatal("admin scope must not load the class")
	}
}

func TestEnsureClassInTeacherSchoolSameSchool(t *testing.T) {
	scope := requestScope{isTeacher: true, schoolID: 1}
	err := ensureClassInTeacherSchool(scope, 5, func(id int64) (*models.MClass, error) {
		return &models.MClass{ID: id, SchoolID: 1}, nil
	})
	if err != nil {
		t.Fatalf("ensureClassInTeacherSchool() error = %v, want nil", err)
	}
}

func TestEnsureClassInTeacherSchoolOtherSchool(t *testing.T) {
	scope := requestScope{isTeacher: true, schoolID: 1}
	err := ensureClassInTeacherSchool(scope, 5, func(id int64) (*models.MClass, error) {
		return &models.MClass{ID: id, SchoolID: 2}, nil
	})
	if !errors.Is(err, domain_err.ErrAksesDitolak) {
		t.Fatalf("ensureClassInTeacherSchool() error = %v, want ErrAksesDitolak", err)
	}
}

func TestEnsureClassInTeacherSchoolLookupError(t *testing.T) {
	scope := requestScope{isTeacher: true, schoolID: 1}
	err := ensureClassInTeacherSchool(scope, 5, func(int64) (*models.MClass, error) {
		return nil, errors.New("not found")
	})
	if !errors.Is(err, domain_err.ErrAksesDitolak) {
		t.Fatalf("ensureClassInTeacherSchool() error = %v, want ErrAksesDitolak", err)
	}
}
