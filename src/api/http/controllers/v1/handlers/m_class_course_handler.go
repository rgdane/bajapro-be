package handlers

import (
	"jk-api/pkg/services/v1"
)

type MClassCourseHandler struct {
	Service services.ClassCourseService
}

func NewMClassCourseHandler(service services.ClassCourseService) *MClassCourseHandler {
	return &MClassCourseHandler{Service: service}
}

func (h *MClassCourseHandler) GetClassCoursesHandler(classID int64) ([]int64, error) {
	return h.Service.GetClassCourseIDs(classID)
}

func (h *MClassCourseHandler) SetClassCoursesHandler(actorID int64, isAdmin bool, classID int64, courseIDs []int64) error {
	return h.Service.SetClassCourses(actorID, isAdmin, classID, courseIDs)
}
