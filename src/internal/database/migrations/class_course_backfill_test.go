package migrations

import (
	"strings"
	"testing"
)

// Catatan: unit test ini hanya memverifikasi bentuk SQL (konstanta), bukan
// eksekusi terhadap PostgreSQL sungguhan. Gap uji DB nyata disebutkan di report.

func TestBackfillClassCourseAccessSQLIsIdempotent(t *testing.T) {
	if !strings.Contains(backfillClassCourseInsertSQL, "ON CONFLICT (class_id, course_id) DO NOTHING") {
		t.Fatalf("backfill insert must be idempotent via ON CONFLICT DO NOTHING;\nSQL:\n%s", backfillClassCourseInsertSQL)
	}
	if !strings.Contains(backfillClassCourseInsertSQL, "sc.isactive = true") {
		t.Fatalf("backfill must only use active enrollments;\nSQL:\n%s", backfillClassCourseInsertSQL)
	}
	if !strings.Contains(backfillClassCourseInsertSQL, "sc.deleted_at IS NULL") {
		t.Fatalf("backfill must skip soft-deleted enrollments;\nSQL:\n%s", backfillClassCourseInsertSQL)
	}
}

func TestStudentCourseUniqueIndexSQL(t *testing.T) {
	if !strings.Contains(studentCourseUniqueIndexSQL, "CREATE UNIQUE INDEX IF NOT EXISTS") {
		t.Fatalf("unique index statement must be idempotent;\nSQL:\n%s", studentCourseUniqueIndexSQL)
	}
	if !strings.Contains(studentCourseUniqueIndexSQL, "uq_student_course_user_course") {
		t.Fatalf("unique index must use expected name;\nSQL:\n%s", studentCourseUniqueIndexSQL)
	}
	if !strings.Contains(studentCourseUniqueIndexSQL, "(user_id, course_id)") {
		t.Fatalf("unique index must cover (user_id, course_id);\nSQL:\n%s", studentCourseUniqueIndexSQL)
	}
}

func TestStudentCourseDedupeSQL(t *testing.T) {
	if !strings.Contains(dedupeStudentCourseUpdateSQL, "ROW_NUMBER() OVER (PARTITION BY user_id, course_id") {
		t.Fatalf("dedupe update must rank rows per (user_id, course_id);\nSQL:\n%s", dedupeStudentCourseUpdateSQL)
	}
	if !strings.Contains(dedupeStudentCourseUpdateSQL, "MAX(total_score)") {
		t.Fatalf("dedupe update must preserve max total_score;\nSQL:\n%s", dedupeStudentCourseUpdateSQL)
	}
	if !strings.Contains(dedupeStudentCourseDeleteSQL, "a.id < b.id") {
		t.Fatalf("dedupe delete must keep the largest id per pair;\nSQL:\n%s", dedupeStudentCourseDeleteSQL)
	}
}
