package controllers

import (
	"fmt"

	"jk-api/api/http/controllers/v1/dto"
	"jk-api/internal/container"

	"github.com/gofiber/fiber/v2"
)

// requestScope menandai apakah request berasal dari teacher dan, jika ya,
// sekolah mana yang membatasi seluruh operasi CRUD-nya.
type requestScope struct {
	isTeacher bool
	schoolID  int64
}

func resolveScope(c *fiber.Ctx, cn *container.AppContainer) (requestScope, error) {
	role, _ := c.Locals("role").(string)
	if role != "teacher" {
		return requestScope{}, nil
	}

	if schoolID, ok := c.Locals("school_id").(int64); ok && schoolID != 0 {
		return requestScope{isTeacher: true, schoolID: schoolID}, nil
	}

	userID, ok := c.Locals("user_id").(int64)
	if !ok {
		return requestScope{}, fiber.ErrForbidden
	}
	user, err := cn.UserHandler.GetUserByIDHandler(userID, dto.UserFilterDto{})
	if err != nil || user.SchoolID == nil {
		return requestScope{}, fiber.ErrForbidden
	}
	return requestScope{isTeacher: true, schoolID: *user.SchoolID}, nil
}

func (s requestScope) schoolPtr() *int64 {
	if !s.isTeacher {
		return nil
	}
	id := s.schoolID
	return &id
}

func (s requestScope) allowUserRole(role string) bool {
	if !s.isTeacher {
		return true
	}
	return role != "admin"
}

// ensureUsersInSchool memastikan setiap user termasuk dalam sekolah yang sama.
func ensureUsersInSchool(cn *container.AppContainer, ids []int64, schoolID int64) error {
	for _, id := range ids {
		user, err := cn.UserHandler.GetUserByIDHandler(id, dto.UserFilterDto{})
		if err != nil {
			return fmt.Errorf("user id %d tidak ditemukan", id)
		}
		if user.SchoolID == nil || *user.SchoolID != schoolID {
			return fmt.Errorf("user id %d bukan dari sekolah Anda", id)
		}
	}
	return nil
}
