package services

import (
	"errors"
	"math"

	"jk-api/api/http/controllers/v1/dto"
	adapter "jk-api/pkg/repository/adapter/sql"
)

var ErrTeacherClassForbidden = errors.New("kelas bukan milik Anda")

type TeacherDashboardService interface {
	GetTeacherDashboard(
		teacherID int64,
		classID *int64,
		courseID int64,
	) (*dto.TeacherDashboardResponse, error)
}

type teacherDashboardService struct {
	repo adapter.TeacherDashboardRepository
}

func NewTeacherDashboardService(repo adapter.TeacherDashboardRepository) TeacherDashboardService {
	return &teacherDashboardService{repo: repo}
}

func (s *teacherDashboardService) GetTeacherDashboard(
	teacherID int64,
	classID *int64,
	courseID int64,
) (*dto.TeacherDashboardResponse, error) {
	allClasses, err := s.repo.FindClasses(teacherID)
	if err != nil {
		return nil, err
	}

	scopedClasses := allClasses
	if classID != nil {
		scopedClasses = nil
		for _, c := range allClasses {
			if c.ID == *classID {
				scopedClasses = append(scopedClasses, c)
				break
			}
		}
		if len(scopedClasses) == 0 {
			return nil, ErrTeacherClassForbidden
		}
	}

	classIDs := make([]int64, 0, len(scopedClasses))
	for _, c := range scopedClasses {
		classIDs = append(classIDs, c.ID)
	}

	studentIDs, err := s.repo.FindStudentIDs(classIDs)
	if err != nil {
		return nil, err
	}

	pending, approved, err := s.repo.FindEssayCounts(studentIDs)
	if err != nil {
		return nil, err
	}

	reviews, err := s.repo.FindPendingReviews(studentIDs, courseID, 10)
	if err != nil {
		return nil, err
	}

	response := &dto.TeacherDashboardResponse{
		TotalClasses:   len(scopedClasses),
		TotalStudents:  len(studentIDs),
		PendingReviews: int(pending),
		ApprovedTasks:  int(approved),
		Progress:       []dto.TeacherProgressDto{},
		ReviewQueue:    make([]dto.TeacherReviewDto, 0, len(reviews)),
		Classes:        make([]dto.TeacherClassDto, 0, len(scopedClasses)),
	}

	for _, r := range reviews {
		response.ReviewQueue = append(response.ReviewQueue, dto.TeacherReviewDto{
			ID:             r.ID,
			StudentID:      r.StudentID,
			StudentName:    r.StudentName,
			CourseID:       r.CourseID,
			CourseName:     r.CourseName,
			SubLessonID:    r.SubLessonID,
			SubLessonTitle: r.SubLessonTitle,
			EssayQuestion:  r.EssayQuestion,
			Answer:         r.Answer,
			UpdatedAt:      r.UpdatedAt,
		})
	}

	enrolledByClass := map[int64]int{}
	completedByClass := map[int64]int{}
	enrolledTotal := 0
	subLessonCount := 0

	if courseID > 0 && len(classIDs) > 0 {
		subLessons, err := s.repo.FindCourseSubLessons(courseID)
		if err != nil {
			return nil, err
		}
		subLessonCount = len(subLessons)

		enrolledRows, err := s.repo.FindEnrolledCounts(classIDs, courseID)
		if err != nil {
			return nil, err
		}
		for _, r := range enrolledRows {
			enrolledByClass[r.ClassID] = r.Enrolled
			enrolledTotal += r.Enrolled
		}

		completedRows, err := s.repo.FindCompletedCounts(classIDs, courseID)
		if err != nil {
			return nil, err
		}
		completedBySubLesson := map[int64]int{}
		for _, r := range completedRows {
			completedBySubLesson[r.SubLessonID] += r.Completed
			completedByClass[r.ClassID] += r.Completed
		}

		for _, sl := range subLessons {
			completed := completedBySubLesson[sl.ID]
			average := 0
			if enrolledTotal > 0 {
				average = int(math.Round(float64(completed) / float64(enrolledTotal) * 100))
			}
			response.Progress = append(response.Progress, dto.TeacherProgressDto{
				SubLessonID:       sl.ID,
				Title:             sl.Title,
				LessonTitle:       sl.LessonTitle,
				AverageProgress:   average,
				CompletedStudents: completed,
				EnrolledStudents:  enrolledTotal,
			})
		}
	}

	for _, c := range scopedClasses {
		average := 0
		enrolled := enrolledByClass[c.ID]
		if enrolled > 0 && subLessonCount > 0 {
			average = int(math.Round(
				float64(completedByClass[c.ID]) / float64(enrolled*subLessonCount) * 100,
			))
		}
		response.Classes = append(response.Classes, dto.TeacherClassDto{
			ID:              c.ID,
			ClassName:       c.ClassName,
			SchoolName:      c.SchoolName,
			StudentCount:    c.StudentCount,
			AverageProgress: average,
		})
	}

	return response, nil
}
