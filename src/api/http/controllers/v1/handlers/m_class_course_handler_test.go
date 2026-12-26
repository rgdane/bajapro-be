package handlers

import (
	"errors"
	"jk-api/pkg/services/v1"
	"testing"
)

var _ services.ClassCourseService = (*fakeClassCourseService)(nil)

type fakeClassCourseService struct {
	getIDs       []int64
	getErr       error
	setErr       error
	setCalled    bool
	setActorID   int64
	setIsAdmin   bool
	setClassID   int64
	setCourseIDs []int64
}

func (f *fakeClassCourseService) GetClassCourseIDs(classID int64) ([]int64, error) {
	return f.getIDs, f.getErr
}

func (f *fakeClassCourseService) SetClassCourses(actorID int64, isAdmin bool, classID int64, courseIDs []int64) error {
	f.setCalled = true
	f.setActorID = actorID
	f.setIsAdmin = isAdmin
	f.setClassID = classID
	f.setCourseIDs = courseIDs
	return f.setErr
}

func (f *fakeClassCourseService) IsCourseAccessibleToStudent(userID, courseID int64) (bool, error) {
	return false, nil
}

func (f *fakeClassCourseService) IsCourseAccessibleToTeacher(userID, courseID int64) (bool, error) {
	return false, nil
}

func (f *fakeClassCourseService) EnsureStudentEnrolled(userID, courseID int64) error {
	return nil
}

func TestGetClassCoursesHandlerReturnsIDs(t *testing.T) {
	fake := &fakeClassCourseService{getIDs: []int64{3, 7}}
	h := NewMClassCourseHandler(fake)

	got, err := h.GetClassCoursesHandler(42)
	if err != nil {
		t.Fatalf("GetClassCoursesHandler() error = %v, want nil", err)
	}
	if len(got) != 2 || got[0] != 3 || got[1] != 7 {
		t.Fatalf("GetClassCoursesHandler() = %v, want [3 7]", got)
	}
}

func TestGetClassCoursesHandlerPropagatesError(t *testing.T) {
	want := errors.New("boom")
	fake := &fakeClassCourseService{getErr: want}
	h := NewMClassCourseHandler(fake)

	_, err := h.GetClassCoursesHandler(42)
	if !errors.Is(err, want) {
		t.Fatalf("GetClassCoursesHandler() error = %v, want %v", err, want)
	}
}

func TestGetClassCoursesHandlerEmptyDoesNotPanic(t *testing.T) {
	fake := &fakeClassCourseService{getIDs: []int64{}}
	h := NewMClassCourseHandler(fake)

	got, err := h.GetClassCoursesHandler(42)
	if err != nil {
		t.Fatalf("GetClassCoursesHandler() error = %v, want nil", err)
	}
	if got == nil {
		t.Fatal("GetClassCoursesHandler() returned nil, want empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("GetClassCoursesHandler() = %v, want empty", got)
	}
}

func TestSetClassCoursesHandlerForwardsArgs(t *testing.T) {
	fake := &fakeClassCourseService{}
	h := NewMClassCourseHandler(fake)

	err := h.SetClassCoursesHandler(10, false, 5, []int64{1, 2})
	if err != nil {
		t.Fatalf("SetClassCoursesHandler() error = %v, want nil", err)
	}
	if !fake.setCalled {
		t.Fatal("SetClassCourses not called")
	}
	if fake.setActorID != 10 || fake.setIsAdmin != false || fake.setClassID != 5 {
		t.Fatalf("SetClassCourses args = (%d,%v,%d), want (10,false,5)", fake.setActorID, fake.setIsAdmin, fake.setClassID)
	}
	if len(fake.setCourseIDs) != 2 || fake.setCourseIDs[0] != 1 || fake.setCourseIDs[1] != 2 {
		t.Fatalf("SetClassCourses courseIDs = %v, want [1 2]", fake.setCourseIDs)
	}
}

func TestSetClassCoursesHandlerPropagatesError(t *testing.T) {
	want := errors.New("boom")
	fake := &fakeClassCourseService{setErr: want}
	h := NewMClassCourseHandler(fake)

	if err := h.SetClassCoursesHandler(10, true, 5, nil); !errors.Is(err, want) {
		t.Fatalf("SetClassCoursesHandler() error = %v, want %v", err, want)
	}
}
