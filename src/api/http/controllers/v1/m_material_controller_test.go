package controllers

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/internal/container"
	"jk-api/pkg/services/v1"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func newTeacherMaterialApp(
	courseSvc services.ClassCourseService,
	materialSvc services.MMaterialService,
	role string,
	userID int64,
) *fiber.App {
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
	app.Get("/teacher/material-tree", GetTeacherCourseMaterialTree(cn))
	return app
}

func TestTeacherMaterialTreeDeniedWhenNoCourseAccess(t *testing.T) {
	course := &fakeGuardClassCourseSvc{teacherOK: false}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newTeacherMaterialApp(course, material, "teacher", 10)

	resp, err := app.Test(httptest.NewRequest("GET", "/teacher/material-tree?courseId=5&levelId=2", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if material.called {
		t.Fatal("material tree must not be loaded when course access is denied")
	}
	if course.teacherCalls != 1 {
		t.Fatalf("teacher access check calls = %d, want 1", course.teacherCalls)
	}
	if course.teacherLastUserID != 10 || course.teacherLastCourse != 5 {
		t.Fatalf(
			"access check args = (user %d, course %d), want (10,5)",
			course.teacherLastUserID, course.teacherLastCourse,
		)
	}
}

func TestTeacherMaterialTreeIncludesAnswersWhenAllowed(t *testing.T) {
	course := &fakeGuardClassCourseSvc{teacherOK: true}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newTeacherMaterialApp(course, material, "teacher", 10)

	resp, err := app.Test(httptest.NewRequest("GET", "/teacher/material-tree?courseId=5&levelId=2", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !material.called {
		t.Fatal("material tree must be loaded when course access is granted")
	}
	if !material.includeAnswers {
		t.Fatal("teacher material tree must include answer keys")
	}
	if material.lastCourseID != 5 || material.lastLevelID != 2 {
		t.Fatalf(
			"material tree args = (course %d, level %d), want (5,2)",
			material.lastCourseID, material.lastLevelID,
		)
	}
}

func TestTeacherMaterialTreeAdminSkipsAccessCheck(t *testing.T) {
	course := &fakeGuardClassCourseSvc{teacherOK: false}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newTeacherMaterialApp(course, material, "admin", 99)

	resp, err := app.Test(httptest.NewRequest("GET", "/teacher/material-tree?courseId=5&levelId=2", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
	if !material.called || !material.includeAnswers {
		t.Fatal("admin material tree must be loaded with answer keys")
	}
	if course.teacherCalls != 0 {
		t.Fatal("admin must not run the teacher course access check")
	}
}

func TestTeacherMaterialTreeForbiddenForStudent(t *testing.T) {
	course := &fakeGuardClassCourseSvc{teacherOK: true}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newTeacherMaterialApp(course, material, "student", 10)

	resp, err := app.Test(httptest.NewRequest("GET", "/teacher/material-tree?courseId=5&levelId=2", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusForbidden)
	}
	if material.called {
		t.Fatal("student must not load the teacher material tree")
	}
	if course.teacherCalls != 0 {
		t.Fatal("student request must not run the teacher course access check")
	}
}

func TestTeacherMaterialTreeMissingRoleForbidden(t *testing.T) {
	course := &fakeGuardClassCourseSvc{teacherOK: true}
	material := &fakeGuardMaterialSvc{tree: []dto.CourseMaterialTreeResponseDto{}}
	app := newTeacherMaterialApp(course, material, "", 10)

	resp, err := app.Test(httptest.NewRequest("GET", "/teacher/material-tree?courseId=5&levelId=2", nil))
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
