package handlers

import (
	"jk-api/api/http/controllers/v1/dto"
	"jk-api/pkg/services/v1"
)

type TeacherDashboardHandler struct {
	Service services.TeacherDashboardService
}

func NewTeacherDashboardHandler(service services.TeacherDashboardService) *TeacherDashboardHandler {
	return &TeacherDashboardHandler{Service: service}
}

func (h *TeacherDashboardHandler) GetTeacherDashboardHandler(
	teacherID int64,
	classID *int64,
	courseID int64,
) (*dto.TeacherDashboardResponse, error) {
	return h.Service.GetTeacherDashboard(teacherID, classID, courseID)
}
