package controllers

import (
	"errors"
	"jk-api/internal/errors/domain_err"
	"jk-api/internal/errors/gorm_err"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func TestResourceErrorStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "not owned", err: domain_err.ErrAksesDitolak, want: fiber.StatusForbidden},
		{name: "not found translated", err: gorm_err.ErrDataTidakDitemukan, want: fiber.StatusNotFound},
		{name: "not found raw", err: gorm.ErrRecordNotFound, want: fiber.StatusNotFound},
		{name: "unknown", err: errors.New("boom"), want: fiber.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resourceErrorStatus(tt.err); got != tt.want {
				t.Fatalf("resourceErrorStatus() = %d, want %d", got, tt.want)
			}
		})
	}
}
