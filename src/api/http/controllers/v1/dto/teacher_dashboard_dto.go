package dto

import "time"

type TeacherDashboardResponse struct {
	TotalClasses   int                  `json:"totalClasses"`
	TotalStudents  int                  `json:"totalStudents"`
	PendingReviews int                  `json:"pendingReviews"`
	ApprovedTasks  int                  `json:"approvedTasks"`
	Progress       []TeacherProgressDto `json:"progress"`
	ReviewQueue    []TeacherReviewDto   `json:"reviewQueue"`
	Classes        []TeacherClassDto    `json:"classes"`
}

type TeacherProgressDto struct {
	SubLessonID       int64  `json:"subLessonId"`
	Title             string `json:"title"`
	LessonTitle       string `json:"lessonTitle"`
	AverageProgress   int    `json:"averageProgress"`
	CompletedStudents int    `json:"completedStudents"`
	EnrolledStudents  int    `json:"enrolledStudents"`
}

type TeacherReviewDto struct {
	ID             int64      `json:"id"`
	StudentID      int64      `json:"studentId"`
	StudentName    string     `json:"studentName"`
	CourseID       int64      `json:"courseId"`
	CourseName     string     `json:"courseName"`
	SubLessonID    int64      `json:"subLessonId"`
	SubLessonTitle string     `json:"subLessonTitle"`
	EssayQuestion  string     `json:"essayQuestion"`
	Answer         string     `json:"answer"`
	UpdatedAt      *time.Time `json:"updatedAt"`
}

type TeacherClassDto struct {
	ID              int64  `json:"id"`
	ClassName       string `json:"className"`
	SchoolName      string `json:"schoolName"`
	StudentCount    int    `json:"studentCount"`
	AverageProgress int    `json:"averageProgress"`
}
