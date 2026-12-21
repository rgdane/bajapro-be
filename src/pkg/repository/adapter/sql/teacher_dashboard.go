package sql

import "time"

type TeacherClassRow struct {
	ID           int64  `gorm:"column:id"`
	ClassName    string `gorm:"column:class_name"`
	SchoolName   string `gorm:"column:school_name"`
	StudentCount int    `gorm:"column:student_count"`
}

type TeacherReviewRow struct {
	ID             int64      `gorm:"column:id"`
	StudentID      int64      `gorm:"column:student_id"`
	StudentName    string     `gorm:"column:student_name"`
	CourseID       int64      `gorm:"column:course_id"`
	CourseName     string     `gorm:"column:course_name"`
	SubLessonID    int64      `gorm:"column:sub_lesson_id"`
	SubLessonTitle string     `gorm:"column:sub_lesson_title"`
	EssayQuestion  string     `gorm:"column:essay_question"`
	Answer         string     `gorm:"column:answer"`
	UpdatedAt      *time.Time `gorm:"column:updated_at"`
}

type TeacherSubLessonRow struct {
	ID          int64  `gorm:"column:id"`
	Title       string `gorm:"column:title"`
	LessonTitle string `gorm:"column:lesson_title"`
}

type TeacherCompletedRow struct {
	ClassID     int64 `gorm:"column:class_id"`
	SubLessonID int64 `gorm:"column:sub_lesson_id"`
	Completed   int   `gorm:"column:completed"`
}

type TeacherEnrolledRow struct {
	ClassID  int64 `gorm:"column:class_id"`
	Enrolled int   `gorm:"column:enrolled"`
}

type TeacherDashboardRepository interface {
	FindClasses(teacherID int64) ([]TeacherClassRow, error)
	FindStudentIDs(classIDs []int64) ([]int64, error)
	FindEssayCounts(userIDs []int64) (pending int64, approved int64, err error)
	FindPendingReviews(userIDs []int64, courseID int64, limit int) ([]TeacherReviewRow, error)
	FindCourseSubLessons(courseID int64) ([]TeacherSubLessonRow, error)
	FindEnrolledCounts(classIDs []int64, courseID int64) ([]TeacherEnrolledRow, error)
	FindCompletedCounts(classIDs []int64, courseID int64) ([]TeacherCompletedRow, error)
}
