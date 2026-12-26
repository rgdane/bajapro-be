package dto

type SetClassCoursesDto struct {
	CourseIDs []int64 `json:"course_ids"`
}

type ClassCourseResponseDto struct {
	ClassID   int64   `json:"class_id"`
	CourseIDs []int64 `json:"course_ids"`
}
