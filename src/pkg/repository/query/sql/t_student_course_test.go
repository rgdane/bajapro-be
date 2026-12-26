package sql

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newDryRunStudentCourseRepo(t *testing.T) (*tStudentCourseRepository, *captureLogger) {
	t.Helper()

	cap := &captureLogger{}
	db, err := gorm.Open(
		postgres.New(postgres.Config{
			DSN: "host=127.0.0.1 port=1 user=test password=test dbname=test sslmode=disable",
		}),
		&gorm.Config{
			DryRun:                 true,
			DisableAutomaticPing:   true,
			SkipDefaultTransaction: true,
			Logger:                 cap,
		},
	)
	if err != nil {
		t.Fatalf("open dry-run db: %v", err)
	}

	return &tStudentCourseRepository{db: db}, cap
}

func TestFindMyCourseFiltersActiveAndNotDeleted(t *testing.T) {
	repo, cap := newDryRunStudentCourseRepo(t)

	if _, err := repo.FindMyCourse(42); err != nil {
		t.Fatalf("FindMyCourse() error = %v", err)
	}

	got := cap.joined()
	if !strings.Contains(got, `from "t_student_course"`) {
		t.Fatalf("expected query on t_student_course; SQL:\n%s", got)
	}
	if !strings.Contains(got, "user_id = 42") {
		t.Fatalf("expected user_id filter; SQL:\n%s", got)
	}
	if !strings.Contains(got, "isactive = true") {
		t.Fatalf("expected isactive = true filter; SQL:\n%s", got)
	}
	if !strings.Contains(got, "deleted_at is null") {
		t.Fatalf("expected deleted_at IS NULL filter; SQL:\n%s", got)
	}
}
