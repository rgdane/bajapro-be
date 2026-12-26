package container

import (
	"jk-api/api/http/controllers/v1/handlers"
	"jk-api/pkg/repository/query/sql"
	"jk-api/pkg/services/v1"
)

func InitMClassCourseContainer() *handlers.MClassCourseHandler {
	classCourseRepo := sql.NewClassCourseRepository()
	userRepo := sql.NewUserRepository()
	classRepo := sql.NewMClassRepository()
	service := services.NewClassCourseService(classCourseRepo, userRepo, classRepo)
	return handlers.NewMClassCourseHandler(service)
}
