package services

import (
	"errors"
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/internal/database/models"
	"jk-api/pkg/repository/adapter/sql"
	"testing"

	"gorm.io/gorm"
)

type myCourseStore struct {
	rows []models.TStudentCourse
}

func (s *myCourseStore) find(userID int64) []models.TStudentCourse {
	out := make([]models.TStudentCourse, 0)
	for _, row := range s.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}
	return out
}

func (s *myCourseStore) ensure(userID, courseID int64) {
	for i := range s.rows {
		if s.rows[i].UserID == userID && s.rows[i].CourseID == courseID {
			s.rows[i].IsActive = true
			return
		}
	}
	s.rows = append(s.rows, models.TStudentCourse{
		UserID:   userID,
		CourseID: courseID,
		IsActive: true,
	})
}

type fakeMyCourseUserRepo struct {
	sql.UserRepository
	users map[int64]*models.User
}

func (r *fakeMyCourseUserRepo) FindUserByID(id int64) (*models.User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

type fakeMyCourseClassCourseService struct {
	ClassCourseService
	mapping   map[int64][]int64
	store     *myCourseStore
	getErr    error
	ensureErr error
	ensured   []int64
}

func (s *fakeMyCourseClassCourseService) GetClassCourseIDs(classID int64) ([]int64, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return append([]int64(nil), s.mapping[classID]...), nil
}

func (s *fakeMyCourseClassCourseService) EnsureStudentEnrolled(userID, courseID int64) error {
	s.ensured = append(s.ensured, courseID)
	if s.ensureErr != nil {
		return s.ensureErr
	}
	s.store.ensure(userID, courseID)
	return nil
}

type fakeMyCourseRepo struct {
	sql.TStudentCourseRepository
	store     *myCourseStore
	findCalls int
}

func (r *fakeMyCourseRepo) FindMyCourse(userID int64) ([]models.TStudentCourse, error) {
	r.findCalls++
	return r.store.find(userID), nil
}

func newMyCourseTestService(
	userRepo sql.UserRepository,
	repo sql.TStudentCourseRepository,
	classCourse ClassCourseService,
) TStudentCourseService {
	return NewTStudentCourseService(
		repo,
		nil,
		nil,
		nil,
		nil,
		userRepo,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		classCourse,
	)
}

func TestGetMyCourseDerivesFromClassMapping(t *testing.T) {
	classID := int64(10)
	store := &myCourseStore{}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1}},
		store:   store,
	}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: &classID},
		}},
		&fakeMyCourseRepo{store: store},
		classCourse,
	)

	got, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}

	if len(got) != 1 || got[0].CourseID != 1 {
		t.Fatalf("GetMyCourse() = %+v, want single course 1", got)
	}
	if len(store.rows) != 1 || store.rows[0].CourseID != 1 {
		t.Fatalf("expected enrollment row for course 1 to be created, got %+v", store.rows)
	}
	if len(classCourse.ensured) != 1 || classCourse.ensured[0] != 1 {
		t.Fatalf("EnsureStudentEnrolled calls = %v, want [1]", classCourse.ensured)
	}
}

func TestGetMyCourseSteadyStateSkipsEnrollmentWrites(t *testing.T) {
	classID := int64(10)
	store := &myCourseStore{rows: []models.TStudentCourse{
		{UserID: 100, CourseID: 1, IsActive: true},
	}}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1}},
		store:   store,
	}
	repo := &fakeMyCourseRepo{store: store}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: &classID},
		}},
		repo,
		classCourse,
	)

	got, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}
	if len(got) != 1 || got[0].CourseID != 1 {
		t.Fatalf("GetMyCourse() = %+v, want course 1", got)
	}
	if len(classCourse.ensured) != 0 {
		t.Fatalf("EnsureStudentEnrolled calls = %v, want none in steady state", classCourse.ensured)
	}
	if repo.findCalls != 1 {
		t.Fatalf("FindMyCourse calls = %d, want 1 without ensured rows", repo.findCalls)
	}
}

func TestGetMyCourseEnsuresOnlyMissingMappings(t *testing.T) {
	classID := int64(10)
	store := &myCourseStore{rows: []models.TStudentCourse{
		{UserID: 100, CourseID: 1, IsActive: true},
	}}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1, 2}},
		store:   store,
	}
	repo := &fakeMyCourseRepo{store: store}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: &classID},
		}},
		repo,
		classCourse,
	)

	got, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("GetMyCourse() = %+v, want courses 1 and 2", got)
	}
	if len(classCourse.ensured) != 1 || classCourse.ensured[0] != 2 {
		t.Fatalf("EnsureStudentEnrolled calls = %v, want [2]", classCourse.ensured)
	}
	if repo.findCalls != 2 {
		t.Fatalf("FindMyCourse calls = %d, want 1 initial + 1 refresh", repo.findCalls)
	}
}

func TestGetMyCourseReturnsEmptyForNonStudent(t *testing.T) {
	classID := int64(10)
	store := &myCourseStore{}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1}},
		store:   store,
	}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			200: {ID: 200, Role: models.RoleTeacher, ClassID: &classID},
		}},
		&fakeMyCourseRepo{store: store},
		classCourse,
	)

	got, err := service.GetMyCourse(200, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("GetMyCourse() = %+v, want empty", got)
	}
	if len(classCourse.ensured) != 0 {
		t.Fatalf("EnsureStudentEnrolled calls = %v, want none", classCourse.ensured)
	}
}

func TestGetMyCourseReturnsEmptyWhenClassMissing(t *testing.T) {
	store := &myCourseStore{}
	classCourse := &fakeMyCourseClassCourseService{store: store}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: nil},
		}},
		&fakeMyCourseRepo{store: store},
		classCourse,
	)

	got, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("GetMyCourse() = %+v, want empty", got)
	}
}

func TestGetMyCourseFiltersStaleEnrollments(t *testing.T) {
	classID := int64(10)
	store := &myCourseStore{rows: []models.TStudentCourse{
		{UserID: 100, CourseID: 1, IsActive: true},
		{UserID: 100, CourseID: 2, IsActive: true},
	}}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1}},
		store:   store,
	}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: &classID},
		}},
		&fakeMyCourseRepo{store: store},
		classCourse,
	)

	got, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{})
	if err != nil {
		t.Fatalf("GetMyCourse() error = %v", err)
	}
	if len(got) != 1 || got[0].CourseID != 1 {
		t.Fatalf("GetMyCourse() = %+v, want only mapped course 1", got)
	}
}

func TestGetMyCoursePropagatesMappingError(t *testing.T) {
	classID := int64(10)
	wantErr := errors.New("mapping gagal")
	store := &myCourseStore{}
	classCourse := &fakeMyCourseClassCourseService{
		mapping: map[int64][]int64{10: {1}},
		store:   store,
		getErr:  wantErr,
	}
	service := newMyCourseTestService(
		&fakeMyCourseUserRepo{users: map[int64]*models.User{
			100: {ID: 100, Role: models.RoleStudent, ClassID: &classID},
		}},
		&fakeMyCourseRepo{store: store},
		classCourse,
	)

	if _, err := service.GetMyCourse(100, dto.TStudentCourseFilterDto{}); !errors.Is(err, wantErr) {
		t.Fatalf("GetMyCourse() error = %v, want %v", err, wantErr)
	}
}

func TestFilterMyCoursesByAllowedIDs(t *testing.T) {
	courses := []models.TStudentCourse{
		{CourseID: 1},
		{CourseID: 2},
		{CourseID: 3},
	}

	tests := []struct {
		name    string
		allowed []int64
		want    []int64
	}{
		{name: "keep only allowed", allowed: []int64{1, 3}, want: []int64{1, 3}},
		{name: "none allowed", allowed: nil, want: nil},
		{name: "all allowed", allowed: []int64{1, 2, 3}, want: []int64{1, 2, 3}},
		{name: "allowed not present", allowed: []int64{9}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterMyCoursesByAllowedIDs(courses, tt.allowed)
			gotIDs := make([]int64, 0, len(got))
			for _, course := range got {
				gotIDs = append(gotIDs, course.CourseID)
			}
			if !equalInt64(gotIDs, tt.want) {
				t.Fatalf("filterMyCoursesByAllowedIDs() = %v, want %v", gotIDs, tt.want)
			}
		})
	}
}
