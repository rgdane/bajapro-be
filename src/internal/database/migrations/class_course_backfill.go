package migrations

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

const dedupeStudentCourseUpdateSQL = `
WITH ranked AS (
  SELECT id, user_id, course_id,
         ROW_NUMBER() OVER (PARTITION BY user_id, course_id ORDER BY id DESC) AS rn,
         MAX(total_score) OVER (PARTITION BY user_id, course_id) AS max_score,
         BOOL_OR(isactive) OVER (PARTITION BY user_id, course_id) AS any_active
  FROM t_student_course
)
UPDATE t_student_course sc
SET total_score = r.max_score,
    isactive = r.any_active,
    deleted_at = CASE WHEN r.any_active THEN NULL ELSE sc.deleted_at END
FROM ranked r
WHERE sc.id = r.id AND r.rn = 1;
`

const dedupeStudentCourseDeleteSQL = `
DELETE FROM t_student_course a
USING t_student_course b
WHERE a.user_id = b.user_id
  AND a.course_id = b.course_id
  AND a.id < b.id;
`

const backfillClassCourseInsertSQL = `
INSERT INTO m_class_course (class_id, course_id, isactive, created_at, updated_at)
SELECT DISTINCT u.class_id, sc.course_id, true, NOW(), NOW()
FROM t_student_course sc
JOIN users u ON u.id = sc.user_id
WHERE u.class_id IS NOT NULL
  AND sc.isactive = true
  AND sc.deleted_at IS NULL
ON CONFLICT (class_id, course_id) DO NOTHING;
`

const studentCourseUniqueIndexSQL = `
CREATE UNIQUE INDEX IF NOT EXISTS uq_student_course_user_course
ON t_student_course (user_id, course_id);
`

// BackfillClassCourseAccess menjaga data lama tetap bisa diakses setelah model
// akses pindah ke m_class_course, sekaligus mencegah duplikat enrollment.
// Idempoten: aman dijalankan di setiap boot. Error dikembalikan agar kegagalan
// (mis. pembuatan unique index) tidak pernah boot diam-diam.
func BackfillClassCourseAccess(db *gorm.DB) error {
	if !db.Migrator().HasTable("t_student_course") ||
		!db.Migrator().HasTable("m_class_course") ||
		!db.Migrator().HasTable("users") {
		log.Println("⏭️ Backfill class-course dilewati: tabel belum tersedia")
		return nil
	}

	if err := db.Exec(dedupeStudentCourseUpdateSQL).Error; err != nil {
		return fmt.Errorf("dedupe t_student_course (update): %w", err)
	}
	if err := db.Exec(dedupeStudentCourseDeleteSQL).Error; err != nil {
		return fmt.Errorf("dedupe t_student_course (delete): %w", err)
	}
	if err := db.Exec(backfillClassCourseInsertSQL).Error; err != nil {
		return fmt.Errorf("backfill m_class_course: %w", err)
	}
	if err := db.Exec(studentCourseUniqueIndexSQL).Error; err != nil {
		return fmt.Errorf("buat unique index t_student_course: %w", err)
	}

	log.Println("✅ Backfill class-course selesai")
	return nil
}
