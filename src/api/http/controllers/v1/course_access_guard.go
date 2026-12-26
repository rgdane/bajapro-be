package controllers

import (
	"jk-api/internal/container"
	"jk-api/internal/errors/domain_err"
)

func ensureStudentCourseAccess(
	cn *container.AppContainer,
	role string,
	userID int64,
	courseID int64,
) error {
	if role != "student" {
		return nil
	}

	ok, err := cn.ClassCourseHandler.
		IsCourseAccessibleToStudentHandler(
			userID,
			courseID,
		)
	if err != nil {
		return err
	}
	if !ok {
		return domain_err.ErrAksesDitolak
	}

	return cn.ClassCourseHandler.
		EnsureStudentEnrolledHandler(
			userID,
			courseID,
		)
}
