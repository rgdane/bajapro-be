package sql

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type captureLogger struct {
	mu    sync.Mutex
	query []string
}

func (l *captureLogger) LogMode(logger.LogLevel) logger.Interface      { return l }
func (l *captureLogger) Info(context.Context, string, ...interface{})  {}
func (l *captureLogger) Warn(context.Context, string, ...interface{})  {}
func (l *captureLogger) Error(context.Context, string, ...interface{}) {}
func (l *captureLogger) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	sql, _ := fc()
	l.mu.Lock()
	l.query = append(l.query, sql)
	l.mu.Unlock()
}

func (l *captureLogger) joined() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.ToLower(strings.Join(l.query, "\n"))
}

func (l *captureLogger) statements() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.query))
	copy(out, l.query)
	return out
}

func newDryRunClassCourseRepo(t *testing.T) (*classCourseRepository, *captureLogger) {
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

	return &classCourseRepository{db: db}, cap
}

// Upsert harus idempoten: dua pemanggilan untuk pasangan yang sama menghasilkan
// INSERT ... ON CONFLICT (class_id, course_id) DO UPDATE, bukan baris baru.
func TestClassCourseUpsertUsesIdempotentConflict(t *testing.T) {
	repo, cap := newDryRunClassCourseRepo(t)

	if err := repo.Upsert(1, 2, true); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	if err := repo.Upsert(1, 2, false); err != nil {
		t.Fatalf("Upsert() second error = %v", err)
	}

	got := cap.joined()
	if n := strings.Count(got, `insert into "m_class_course"`); n != 2 {
		t.Fatalf("expected 2 upsert inserts, got %d; SQL:\n%s", n, got)
	}
	if !strings.Contains(got, `on conflict ("class_id","course_id")`) {
		t.Fatalf("expected ON CONFLICT (class_id, course_id); SQL:\n%s", got)
	}
	if !strings.Contains(got, "do update set") {
		t.Fatalf("expected DO UPDATE; SQL:\n%s", got)
	}

	stmts := cap.statements()
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(stmts))
	}
	if !strings.Contains(strings.ToLower(stmts[0]), "true") {
		t.Fatalf("first upsert should persist active=true; SQL:\n%s", stmts[0])
	}
	if !strings.Contains(strings.ToLower(stmts[1]), "false") {
		t.Fatalf("second upsert must persist active=false (not default true); SQL:\n%s", stmts[1])
	}
}

func TestClassCourseExistsQueriesPair(t *testing.T) {
	repo, cap := newDryRunClassCourseRepo(t)

	if _, err := repo.Exists(3, 4); err != nil {
		t.Fatalf("Exists() error = %v", err)
	}

	got := cap.joined()
	if !strings.Contains(got, `from "m_class_course"`) {
		t.Fatalf("expected query on m_class_course; SQL:\n%s", got)
	}
	if !strings.Contains(got, "class_id = 3") || !strings.Contains(got, "course_id = 4") {
		t.Fatalf("expected class_id/course_id filter; SQL:\n%s", got)
	}
}

func TestClassCourseExistsCourseInSchoolJoinsActiveClass(t *testing.T) {
	repo, cap := newDryRunClassCourseRepo(t)

	if _, err := repo.ExistsCourseInSchool(4, 9); err != nil {
		t.Fatalf("ExistsCourseInSchool() error = %v", err)
	}

	got := cap.joined()
	if !strings.Contains(got, "from m_class_course as cc") {
		t.Fatalf("expected query on m_class_course alias cc; SQL:\n%s", got)
	}
	if !strings.Contains(got, "join m_class c") {
		t.Fatalf("expected join with m_class; SQL:\n%s", got)
	}
	if !strings.Contains(got, "cc.course_id = 4") || !strings.Contains(got, "c.school_id = 9") {
		t.Fatalf("expected course/school filters; SQL:\n%s", got)
	}
	if !strings.Contains(got, "cc.isactive = true") || !strings.Contains(got, "c.isactive = true") {
		t.Fatalf("expected active filters on both tables; SQL:\n%s", got)
	}
	if !strings.Contains(got, "c.deleted_at is null") {
		t.Fatalf("expected soft-deleted classes to be excluded; SQL:\n%s", got)
	}
}

func TestClassCourseListByClassIDFiltersActive(t *testing.T) {
	repo, cap := newDryRunClassCourseRepo(t)

	if _, err := repo.ListByClassID(7); err != nil {
		t.Fatalf("ListByClassID() error = %v", err)
	}

	got := cap.joined()
	if !strings.Contains(got, `from "m_class_course"`) {
		t.Fatalf("expected query on m_class_course; SQL:\n%s", got)
	}
	if !strings.Contains(got, "class_id = 7") {
		t.Fatalf("expected class_id filter; SQL:\n%s", got)
	}
	if !strings.Contains(got, "isactive = true") {
		t.Fatalf("expected isactive = true filter; SQL:\n%s", got)
	}
}

func TestClassCourseListStudentIDsByClassIDQueriesStudents(t *testing.T) {
	repo, cap := newDryRunClassCourseRepo(t)

	if _, err := repo.ListStudentIDsByClassID(5); err != nil {
		t.Fatalf("ListStudentIDsByClassID() error = %v", err)
	}

	got := cap.joined()
	if !strings.Contains(got, `from "users"`) {
		t.Fatalf("expected query on users; SQL:\n%s", got)
	}
	if !strings.Contains(got, "class_id = 5") {
		t.Fatalf("expected class_id filter; SQL:\n%s", got)
	}
	if !strings.Contains(got, "role = 'student'") {
		t.Fatalf("expected student role filter; SQL:\n%s", got)
	}
}

func TestStudentCourseAccessAssignments(t *testing.T) {
	active := studentCourseAccessAssignments(true)
	if active["isactive"] != true {
		t.Fatalf("active isactive = %v, want true", active["isactive"])
	}
	if active["deleted_at"] != nil {
		t.Fatalf("active deleted_at = %v, want nil", active["deleted_at"])
	}

	inactive := studentCourseAccessAssignments(false)
	if inactive["isactive"] != false {
		t.Fatalf("inactive isactive = %v, want false", inactive["isactive"])
	}
	deletedAt, ok := inactive["deleted_at"].(*time.Time)
	if !ok || deletedAt == nil {
		t.Fatalf("inactive deleted_at = %v, want non-nil *time.Time", inactive["deleted_at"])
	}
}

func TestClassCourseSetStudentCourseActiveUpdatesAllThenInserts(t *testing.T) {
	for _, tt := range []struct {
		name   string
		active bool
	}{
		{name: "activate", active: true},
		{name: "deactivate", active: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo, cap := newDryRunClassCourseRepo(t)

			if err := repo.SetStudentCourseActive(11, 22, tt.active); err != nil {
				t.Fatalf("SetStudentCourseActive() error = %v", err)
			}

			got := cap.joined()
			if !strings.Contains(got, `update "t_student_course"`) {
				t.Fatalf("expected update on all t_student_course matches; SQL:\n%s", got)
			}
			if !strings.Contains(got, `insert into "t_student_course"`) {
				t.Fatalf("expected insert when update affects zero rows; SQL:\n%s", got)
			}
			if strings.Contains(got, "limit") {
				t.Fatalf("update must target all matching rows, not LIMIT 1; SQL:\n%s", got)
			}
			if strings.Contains(got, "delete from") {
				t.Fatalf("SetStudentCourseActive must not delete rows; SQL:\n%s", got)
			}

			stmts := cap.statements()
			if len(stmts) < 2 {
				t.Fatalf("expected update then insert statements, got %d; SQL:\n%s", len(stmts), got)
			}
			update := strings.ToLower(stmts[0])
			if !strings.Contains(update, `update "t_student_course"`) {
				t.Fatalf("first statement must be the update; SQL:\n%s", update)
			}
			if !strings.Contains(update, "user_id = 11") || !strings.Contains(update, "course_id = 22") {
				t.Fatalf("update must filter by user_id/course_id; SQL:\n%s", update)
			}
			if !strings.Contains(update, "isactive") || !strings.Contains(update, "deleted_at") {
				t.Fatalf("update must set isactive/deleted_at; SQL:\n%s", update)
			}

			var insert string
			for _, stmt := range stmts {
				lower := strings.ToLower(stmt)
				if strings.Contains(lower, `insert into "t_student_course"`) {
					insert = lower
				}
			}
			wantBool := "false"
			wantNullDeletedAt := false
			if tt.active {
				wantBool = "true"
				wantNullDeletedAt = true
			}
			if !strings.Contains(insert, wantBool) {
				t.Fatalf("insert must persist isactive=%s; SQL:\n%s", wantBool, insert)
			}
			if strings.Contains(insert, "null") != wantNullDeletedAt {
				t.Fatalf("deleted_at null expectation=%t; SQL:\n%s", wantNullDeletedAt, insert)
			}
			if !strings.Contains(insert, `on conflict ("user_id","course_id")`) {
				t.Fatalf("insert must upsert on ON CONFLICT (user_id, course_id); SQL:\n%s", insert)
			}
			if !strings.Contains(insert, "do update set") {
				t.Fatalf("insert must upsert with DO UPDATE to survive races; SQL:\n%s", insert)
			}
			for _, col := range []string{"isactive", "deleted_at", "updated_at"} {
				if !strings.Contains(insert, col) {
					t.Fatalf("upsert DO UPDATE must set %s; SQL:\n%s", col, insert)
				}
			}
		})
	}
}
