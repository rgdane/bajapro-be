package services

import (
	"errors"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/pkg/repository/adapter/sql"
	"sort"
	"testing"

	"gorm.io/gorm"
)

type fakeEnrollment struct {
	userID     int64
	courseID   int64
	active     bool
	totalScore int
}

type fakeClassCourseRepo struct {
	mappings     map[int64]map[int64]bool
	classSchools map[int64]int64
	enrollments  []*fakeEnrollment
	students     map[int64][]int64
}

func newFakeClassCourseRepo() *fakeClassCourseRepo {
	return &fakeClassCourseRepo{
		mappings: map[int64]map[int64]bool{},
		students: map[int64][]int64{},
	}
}

func (r *fakeClassCourseRepo) WithTx(tx *gorm.DB) sql.ClassCourseRepository { return r }

func (r *fakeClassCourseRepo) ListByClassID(classID int64) ([]models.MClassCourse, error) {
	courses := r.mappings[classID]
	ids := make([]int64, 0, len(courses))
	for courseID, active := range courses {
		if active {
			ids = append(ids, courseID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	rows := make([]models.MClassCourse, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, models.MClassCourse{ClassID: classID, CourseID: id, IsActive: true})
	}
	return rows, nil
}

func (r *fakeClassCourseRepo) Exists(classID, courseID int64) (bool, error) {
	_, ok := r.mappings[classID][courseID]
	return ok, nil
}

func (r *fakeClassCourseRepo) ExistsCourseInSchool(courseID, schoolID int64) (bool, error) {
	for classID, courses := range r.mappings {
		if r.classSchools[classID] != schoolID {
			continue
		}
		if courses[courseID] {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeClassCourseRepo) Upsert(classID, courseID int64, active bool) error {
	if r.mappings[classID] == nil {
		r.mappings[classID] = map[int64]bool{}
	}
	r.mappings[classID][courseID] = active
	return nil
}

func (r *fakeClassCourseRepo) ListStudentIDsByClassID(classID int64) ([]int64, error) {
	return append([]int64(nil), r.students[classID]...), nil
}

func (r *fakeClassCourseRepo) SetStudentCourseActive(userID, courseID int64, active bool) error {
	updated := false
	for _, enrollment := range r.enrollments {
		if enrollment.userID == userID && enrollment.courseID == courseID {
			enrollment.active = active
			updated = true
		}
	}
	if !updated {
		r.enrollments = append(r.enrollments, &fakeEnrollment{
			userID:   userID,
			courseID: courseID,
			active:   active,
		})
	}
	return nil
}

func (r *fakeClassCourseRepo) enrollment(userID, courseID int64) *fakeEnrollment {
	for _, enrollment := range r.enrollments {
		if enrollment.userID == userID && enrollment.courseID == courseID {
			return enrollment
		}
	}
	return nil
}

type fakeClassRepo struct {
	sql.MClassRepository
	classes  map[int64]*models.MClass
	schoolID *int64
}

func (r *fakeClassRepo) WithTx(tx *gorm.DB) sql.MClassRepository { return r }

func (r *fakeClassRepo) WithWhere(query interface{}, args ...interface{}) sql.MClassRepository {
	clone := *r
	if len(args) == 1 {
		if schoolID, ok := args[0].(int64); ok {
			clone.schoolID = &schoolID
		}
	}
	return &clone
}

func (r *fakeClassRepo) FindMClassByID(id int64) (*models.MClass, error) {
	class, ok := r.classes[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return class, nil
}

func (r *fakeClassRepo) FindMClass() ([]models.MClass, error) {
	result := make([]models.MClass, 0, len(r.classes))
	for _, class := range r.classes {
		if r.schoolID != nil && class.SchoolID != *r.schoolID {
			continue
		}
		result = append(result, *class)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

type fakeUserRepo struct {
	sql.UserRepository
	users map[int64]*models.User
}

func (r *fakeUserRepo) WithTx(tx *gorm.DB) sql.UserRepository { return r }

func (r *fakeUserRepo) FindUserByID(id int64) (*models.User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func newFakeClassCourseService(
	classCourseRepo *fakeClassCourseRepo,
	userRepo *fakeUserRepo,
	classRepo *fakeClassRepo,
) *classCourseService {
	return &classCourseService{
		classCourseRepo: classCourseRepo,
		userRepo:        userRepo,
		classRepo:       classRepo,
		runInTx: func(fn func(tx *gorm.DB) error) error {
			return fn(nil)
		},
	}
}

func TestDiffCourseIDs(t *testing.T) {
	tests := []struct {
		name       string
		current    []int64
		desired    []int64
		wantAdd    []int64
		wantRemove []int64
	}{
		{name: "no change", current: []int64{1, 2}, desired: []int64{1, 2}},
		{name: "add course", current: []int64{1}, desired: []int64{1, 2}, wantAdd: []int64{2}},
		{name: "remove course", current: []int64{1, 2}, desired: []int64{1}, wantRemove: []int64{2}},
		{name: "replace course", current: []int64{1, 2}, desired: []int64{2, 3}, wantAdd: []int64{3}, wantRemove: []int64{1}},
		{name: "empty current", current: nil, desired: []int64{3, 1}, wantAdd: []int64{1, 3}},
		{name: "duplicate desired", current: []int64{1}, desired: []int64{2, 2}, wantAdd: []int64{2}, wantRemove: []int64{1}},
		{name: "empty desired", current: []int64{1, 2}, desired: nil, wantRemove: []int64{1, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			add, remove := diffCourseIDs(tt.current, tt.desired)
			if !equalInt64(add, tt.wantAdd) {
				t.Fatalf("add = %v, want %v", add, tt.wantAdd)
			}
			if !equalInt64(remove, tt.wantRemove) {
				t.Fatalf("remove = %v, want %v", remove, tt.wantRemove)
			}
		})
	}
}

func TestSetClassCoursesIsIdempotent(t *testing.T) {
	classCourseRepo := newFakeClassCourseRepo()
	classCourseRepo.students[10] = []int64{100, 101}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: true},
	}}
	service := newFakeClassCourseService(classCourseRepo, &fakeUserRepo{}, classRepo)

	if err := service.SetClassCourses(1, true, 10, []int64{1, 2}); err != nil {
		t.Fatalf("SetClassCourses() first call error = %v", err)
	}
	if err := service.SetClassCourses(1, true, 10, []int64{1, 2}); err != nil {
		t.Fatalf("SetClassCourses() second call error = %v", err)
	}

	if got := len(classCourseRepo.enrollments); got != 4 {
		t.Fatalf("enrollments = %d, want 4", got)
	}
	for _, enrollment := range classCourseRepo.enrollments {
		if !enrollment.active {
			t.Fatalf("enrollment %d/%d is inactive, want active", enrollment.userID, enrollment.courseID)
		}
	}
}

func TestSetClassCoursesDisablesRemovedCourseAndKeepsScores(t *testing.T) {
	classCourseRepo := newFakeClassCourseRepo()
	classCourseRepo.mappings[10] = map[int64]bool{1: true, 2: true}
	classCourseRepo.students[10] = []int64{100}
	classCourseRepo.enrollments = []*fakeEnrollment{
		{userID: 100, courseID: 1, active: true, totalScore: 10},
		{userID: 100, courseID: 2, active: true, totalScore: 55},
	}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: true},
	}}
	service := newFakeClassCourseService(classCourseRepo, &fakeUserRepo{}, classRepo)

	if err := service.SetClassCourses(1, true, 10, []int64{1}); err != nil {
		t.Fatalf("SetClassCourses() error = %v", err)
	}

	if !classCourseRepo.mappings[10][1] {
		t.Fatalf("mapping course 1 is inactive, want active")
	}
	if classCourseRepo.mappings[10][2] {
		t.Fatalf("mapping course 2 is active, want inactive")
	}

	kept := classCourseRepo.enrollment(100, 1)
	if kept == nil || !kept.active {
		t.Fatalf("course 1 enrollment = %+v, want active", kept)
	}
	removed := classCourseRepo.enrollment(100, 2)
	if removed == nil || removed.active {
		t.Fatalf("course 2 enrollment = %+v, want inactive", removed)
	}
	if removed.totalScore != 55 {
		t.Fatalf("course 2 total score = %d, want 55", removed.totalScore)
	}
}

func TestIsCourseAccessibleToStudent(t *testing.T) {
	classID := int64(10)
	classCourseRepo := newFakeClassCourseRepo()
	userRepo := &fakeUserRepo{users: map[int64]*models.User{
		1: {ID: 1, Role: models.RoleStudent, ClassID: &classID},
		2: {ID: 2, Role: models.RoleTeacher, ClassID: &classID},
		3: {ID: 3, Role: models.RoleStudent},
	}}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: true},
	}}
	service := newFakeClassCourseService(classCourseRepo, userRepo, classRepo)

	accessible, err := service.IsCourseAccessibleToStudent(1, 7)
	if err != nil {
		t.Fatalf("IsCourseAccessibleToStudent() error = %v", err)
	}
	if accessible {
		t.Fatalf("course 7 accessible before mapping, want false")
	}

	classCourseRepo.mappings[10] = map[int64]bool{7: true}

	accessible, err = service.IsCourseAccessibleToStudent(1, 7)
	if err != nil {
		t.Fatalf("IsCourseAccessibleToStudent() error = %v", err)
	}
	if !accessible {
		t.Fatalf("course 7 accessible after mapping, want true")
	}

	for _, userID := range []int64{2, 3} {
		accessible, err = service.IsCourseAccessibleToStudent(userID, 7)
		if err != nil {
			t.Fatalf("IsCourseAccessibleToStudent(%d) error = %v", userID, err)
		}
		if accessible {
			t.Fatalf("IsCourseAccessibleToStudent(%d) = true, want false", userID)
		}
	}
}

func TestIsCourseAccessibleToStudentRejectsInactiveClass(t *testing.T) {
	tests := []struct {
		name   string
		class  *models.MClass
		exists bool
	}{
		{name: "inactive class", class: &models.MClass{ID: 10, SchoolID: 1, IsActive: false}, exists: true},
		{name: "missing class", exists: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			classID := int64(10)
			classCourseRepo := newFakeClassCourseRepo()
			classCourseRepo.mappings[10] = map[int64]bool{7: true}
			classes := map[int64]*models.MClass{}
			if tt.exists {
				classes[10] = tt.class
			}
			service := newFakeClassCourseService(
				classCourseRepo,
				&fakeUserRepo{users: map[int64]*models.User{
					1: {ID: 1, Role: models.RoleStudent, ClassID: &classID},
				}},
				&fakeClassRepo{classes: classes},
			)

			accessible, err := service.IsCourseAccessibleToStudent(1, 7)
			if err != nil {
				t.Fatalf("IsCourseAccessibleToStudent() error = %v", err)
			}
			if accessible {
				t.Fatal("IsCourseAccessibleToStudent() = true, want false for unusable class")
			}
		})
	}
}

func TestSetClassCoursesRejectsInactiveClass(t *testing.T) {
	classCourseRepo := newFakeClassCourseRepo()
	classCourseRepo.students[10] = []int64{100}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: false},
	}}
	service := newFakeClassCourseService(classCourseRepo, &fakeUserRepo{}, classRepo)

	if err := service.SetClassCourses(1, true, 10, []int64{1}); err == nil {
		t.Fatal("SetClassCourses() error = nil, want inactive class rejection")
	}
	if len(classCourseRepo.mappings[10]) != 0 {
		t.Fatalf("mappings = %+v, want none for inactive class", classCourseRepo.mappings[10])
	}
	if len(classCourseRepo.enrollments) != 0 {
		t.Fatalf("enrollments = %d, want 0 after inactive class rejection", len(classCourseRepo.enrollments))
	}
}

func TestIsCourseAccessibleToTeacher(t *testing.T) {
	schoolID := int64(1)
	classCourseRepo := newFakeClassCourseRepo()
	classCourseRepo.mappings[20] = map[int64]bool{7: true}
	classCourseRepo.mappings[30] = map[int64]bool{8: true}
	classCourseRepo.classSchools = map[int64]int64{20: 1, 30: 2}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: true},
		20: {ID: 20, SchoolID: 1, IsActive: true},
		30: {ID: 30, SchoolID: 2, IsActive: true},
	}}
	userRepo := &fakeUserRepo{users: map[int64]*models.User{
		5: {ID: 5, Role: models.RoleTeacher, SchoolID: &schoolID},
		6: {ID: 6, Role: models.RoleStudent, SchoolID: &schoolID},
		7: {ID: 7, Role: models.RoleTeacher},
	}}
	service := newFakeClassCourseService(classCourseRepo, userRepo, classRepo)

	accessible, err := service.IsCourseAccessibleToTeacher(5, 7)
	if err != nil {
		t.Fatalf("IsCourseAccessibleToTeacher() error = %v", err)
	}
	if !accessible {
		t.Fatalf("course 7 accessible to teacher in same school, want true")
	}

	accessible, err = service.IsCourseAccessibleToTeacher(5, 8)
	if err != nil {
		t.Fatalf("IsCourseAccessibleToTeacher() error = %v", err)
	}
	if accessible {
		t.Fatalf("course 8 mapped only to another school, want false")
	}

	for _, userID := range []int64{6, 7} {
		accessible, err = service.IsCourseAccessibleToTeacher(userID, 7)
		if err != nil {
			t.Fatalf("IsCourseAccessibleToTeacher(%d) error = %v", userID, err)
		}
		if accessible {
			t.Fatalf("IsCourseAccessibleToTeacher(%d) = true, want false", userID)
		}
	}
}

func TestSetClassCoursesRejectsActorFromAnotherSchool(t *testing.T) {
	actorSchoolID := int64(2)
	classCourseRepo := newFakeClassCourseRepo()
	classCourseRepo.students[10] = []int64{100}
	classRepo := &fakeClassRepo{classes: map[int64]*models.MClass{
		10: {ID: 10, SchoolID: 1, IsActive: true},
	}}
	userRepo := &fakeUserRepo{users: map[int64]*models.User{
		5: {ID: 5, Role: models.RoleTeacher, SchoolID: &actorSchoolID},
	}}
	service := newFakeClassCourseService(classCourseRepo, userRepo, classRepo)

	err := service.SetClassCourses(5, false, 10, []int64{1})
	if !errors.Is(err, domain_err.ErrAksesDitolak) {
		t.Fatalf("SetClassCourses() error = %v, want %v", err, domain_err.ErrAksesDitolak)
	}
	if len(classCourseRepo.enrollments) != 0 {
		t.Fatalf("enrollments = %d, want 0 after rejected call", len(classCourseRepo.enrollments))
	}
}

func TestEnsureStudentEnrolledIsIdempotent(t *testing.T) {
	classCourseRepo := newFakeClassCourseRepo()
	service := newFakeClassCourseService(classCourseRepo, &fakeUserRepo{}, &fakeClassRepo{})

	if err := service.EnsureStudentEnrolled(100, 7); err != nil {
		t.Fatalf("EnsureStudentEnrolled() first call error = %v", err)
	}
	if err := service.EnsureStudentEnrolled(100, 7); err != nil {
		t.Fatalf("EnsureStudentEnrolled() second call error = %v", err)
	}

	if len(classCourseRepo.enrollments) != 1 {
		t.Fatalf("enrollments = %d, want 1", len(classCourseRepo.enrollments))
	}
	if enrollment := classCourseRepo.enrollment(100, 7); enrollment == nil || !enrollment.active {
		t.Fatalf("enrollment = %+v, want active", enrollment)
	}
}

func equalInt64(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
