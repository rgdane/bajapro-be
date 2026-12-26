package services

import (
	"errors"
	"fmt"
	"jk-api/internal/config"
	"jk-api/internal/database/models"
	"jk-api/internal/errors/domain_err"
	"jk-api/internal/errors/gorm_err"
	"jk-api/pkg/repository/adapter/sql"
	"sort"

	"gorm.io/gorm"
)

type ClassCourseService interface {
	GetClassCourseIDs(classID int64) ([]int64, error)
	SetClassCourses(actorID int64, isAdmin bool, classID int64, courseIDs []int64) error
	IsCourseAccessibleToStudent(userID, courseID int64) (bool, error)
	IsCourseAccessibleToTeacher(userID, courseID int64) (bool, error)
	EnsureStudentEnrolled(userID, courseID int64) error
}

type classCourseService struct {
	classCourseRepo sql.ClassCourseRepository
	userRepo        sql.UserRepository
	classRepo       sql.MClassRepository
	runInTx         func(fn func(tx *gorm.DB) error) error
}

func NewClassCourseService(
	classCourseRepo sql.ClassCourseRepository,
	userRepo sql.UserRepository,
	classRepo sql.MClassRepository,
) ClassCourseService {
	return &classCourseService{
		classCourseRepo: classCourseRepo,
		userRepo:        userRepo,
		classRepo:       classRepo,
		runInTx: func(fn func(tx *gorm.DB) error) error {
			return config.DB.Transaction(fn)
		},
	}
}

func (s *classCourseService) GetClassCourseIDs(classID int64) ([]int64, error) {
	rows, err := s.classCourseRepo.ListByClassID(classID)
	if err != nil {
		return nil, gorm_err.TranslateGormError(err)
	}
	return courseIDsFromRows(rows), nil
}

func (s *classCourseService) SetClassCourses(
	actorID int64,
	isAdmin bool,
	classID int64,
	courseIDs []int64,
) error {
	return s.runInTx(func(tx *gorm.DB) error {
		classRepo := s.classRepo.WithTx(tx)
		userRepo := s.userRepo.WithTx(tx)
		repo := s.classCourseRepo.WithTx(tx)

		class, err := classRepo.FindMClassByID(classID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("kelas tidak ditemukan")
			}
			return gorm_err.TranslateGormError(err)
		}

		if !class.IsActive {
			return fmt.Errorf("kelas tidak aktif")
		}

		if !isAdmin {
			actor, err := userRepo.FindUserByID(actorID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return domain_err.ErrAksesDitolak
				}
				return gorm_err.TranslateGormError(err)
			}
			if actor.SchoolID == nil || *actor.SchoolID != class.SchoolID {
				return domain_err.ErrAksesDitolak
			}
		}

		currentRows, err := repo.ListByClassID(classID)
		if err != nil {
			return gorm_err.TranslateGormError(err)
		}

		desired := uniqueCourseIDs(courseIDs)
		add, remove := diffCourseIDs(courseIDsFromRows(currentRows), desired)

		for _, courseID := range add {
			if err := repo.Upsert(classID, courseID, true); err != nil {
				return gorm_err.TranslateGormError(err)
			}
		}
		for _, courseID := range remove {
			if err := repo.Upsert(classID, courseID, false); err != nil {
				return gorm_err.TranslateGormError(err)
			}
		}

		students, err := repo.ListStudentIDsByClassID(classID)
		if err != nil {
			return gorm_err.TranslateGormError(err)
		}

		for _, courseID := range desired {
			for _, studentID := range students {
				if err := repo.SetStudentCourseActive(studentID, courseID, true); err != nil {
					return gorm_err.TranslateGormError(err)
				}
			}
		}
		for _, courseID := range remove {
			for _, studentID := range students {
				if err := repo.SetStudentCourseActive(studentID, courseID, false); err != nil {
					return gorm_err.TranslateGormError(err)
				}
			}
		}

		return nil
	})
}

func (s *classCourseService) IsCourseAccessibleToStudent(userID, courseID int64) (bool, error) {
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, gorm_err.TranslateGormError(err)
	}

	if user.Role != models.RoleStudent || user.ClassID == nil {
		return false, nil
	}

	class, err := s.classRepo.FindMClassByID(*user.ClassID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, gorm_err.TranslateGormError(err)
	}
	if class == nil || !class.IsActive {
		return false, nil
	}

	rows, err := s.classCourseRepo.ListByClassID(*user.ClassID)
	if err != nil {
		return false, gorm_err.TranslateGormError(err)
	}
	return containsCourse(rows, courseID), nil
}

func (s *classCourseService) IsCourseAccessibleToTeacher(userID, courseID int64) (bool, error) {
	user, err := s.userRepo.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, gorm_err.TranslateGormError(err)
	}

	if user.Role != models.RoleTeacher || user.SchoolID == nil {
		return false, nil
	}

	classes, err := s.classRepo.WithWhere("school_id = ?", *user.SchoolID).FindMClass()
	if err != nil {
		return false, gorm_err.TranslateGormError(err)
	}

	for _, class := range classes {
		rows, err := s.classCourseRepo.ListByClassID(class.ID)
		if err != nil {
			return false, gorm_err.TranslateGormError(err)
		}
		if containsCourse(rows, courseID) {
			return true, nil
		}
	}

	return false, nil
}

func (s *classCourseService) EnsureStudentEnrolled(userID, courseID int64) error {
	if err := s.classCourseRepo.SetStudentCourseActive(userID, courseID, true); err != nil {
		return gorm_err.TranslateGormError(err)
	}
	return nil
}

func courseIDsFromRows(rows []models.MClassCourse) []int64 {
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.IsActive {
			ids = append(ids, row.CourseID)
		}
	}
	return ids
}

func containsCourse(rows []models.MClassCourse, courseID int64) bool {
	for _, row := range rows {
		if row.IsActive && row.CourseID == courseID {
			return true
		}
	}
	return false
}

func uniqueCourseIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func diffCourseIDs(current, desired []int64) (add, remove []int64) {
	currentSet := courseIDSet(current)
	desiredSet := courseIDSet(desired)

	for _, id := range uniqueCourseIDs(desired) {
		if _, exists := currentSet[id]; !exists {
			add = append(add, id)
		}
	}
	for _, id := range uniqueCourseIDs(current) {
		if _, exists := desiredSet[id]; !exists {
			remove = append(remove, id)
		}
	}

	return add, remove
}

func courseIDSet(ids []int64) map[int64]struct{} {
	set := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}
