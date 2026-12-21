package container

import (
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/pkg/repository/query/sql"
	"jk-api/pkg/services/v1"
)

func InitTeacherDashboardContainer() *handlers.TeacherDashboardHandler {
	repo := sql.NewTeacherDashboardRepository()
	service := services.NewTeacherDashboardService(repo)
	return handlers.NewTeacherDashboardHandler(service)
}
