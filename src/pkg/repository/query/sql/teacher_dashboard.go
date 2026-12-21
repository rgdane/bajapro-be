package sql

import (
	"jk-api/internal/config"
	adapter "jk-api/pkg/repository/adapter/sql"

	"gorm.io/gorm"
)

type teacherDashboardRepository struct {
	db *gorm.DB
}

func NewTeacherDashboardRepository() adapter.TeacherDashboardRepository {
	return &teacherDashboardRepository{db: config.DB}
}

func (repo *teacherDashboardRepository) FindClasses(teacherID int64) ([]adapter.TeacherClassRow, error) {
	var rows []adapter.TeacherClassRow

	err := repo.db.Raw(`
		SELECT c.id,
		       c.class_name,
		       COALESCE(s.school_name, '') AS school_name,
		       COUNT(u.id) AS student_count
		FROM m_class c
		LEFT JOIN m_school s ON s.id = c.school_id
		LEFT JOIN users u
			ON u.class_id = c.id
			AND u.role = 'student'
			AND u.isactive = true
			AND u.deleted_at IS NULL
		WHERE c.teacher_id = ?
		  AND c.isactive = true
		  AND c.deleted_at IS NULL
		GROUP BY c.id, c.class_name, s.school_name
		ORDER BY c.class_name
	`, teacherID).Scan(&rows).Error

	return rows, err
}

func (repo *teacherDashboardRepository) FindStudentIDs(classIDs []int64) ([]int64, error) {
	var ids []int64

	if len(classIDs) == 0 {
		return ids, nil
	}

	err := repo.db.
		Table("users").
		Where("class_id IN ?", classIDs).
		Where("role = ?", "student").
		Where("isactive = ?", true).
		Where("deleted_at IS NULL").
		Pluck("id", &ids).Error

	return ids, err
}

func (repo *teacherDashboardRepository) FindEssayCounts(userIDs []int64) (pending int64, approved int64, err error) {
	if len(userIDs) == 0 {
		return 0, 0, nil
	}

	var row struct {
		Pending  int64 `gorm:"column:pending"`
		Approved int64 `gorm:"column:approved"`
	}

	err = repo.db.Raw(`
		SELECT COUNT(*) FILTER (WHERE is_approved_by_teacher = false) AS pending,
		       COUNT(*) FILTER (WHERE is_approved_by_teacher = true) AS approved
		FROM t_essay_answer
		WHERE user_id IN ?
	`, userIDs).Scan(&row).Error

	return row.Pending, row.Approved, err
}

func (repo *teacherDashboardRepository) FindPendingReviews(userIDs []int64, courseID int64, limit int) ([]adapter.TeacherReviewRow, error) {
	var rows []adapter.TeacherReviewRow

	if len(userIDs) == 0 {
		return rows, nil
	}

	query := `
		SELECT ea.id,
		       ea.user_id AS student_id,
		       u.name AS student_name,
		       co.id AS course_id,
		       co.course_name,
		       sl.id AS sub_lesson_id,
		       sl.title AS sub_lesson_title,
		       eq.essay_question,
		       ea.answer,
		       ea.updated_at
		FROM t_essay_answer ea
		JOIN users u ON u.id = ea.user_id
		JOIN t_essay_question eq ON eq.id = ea.essay_question_id
		JOIN m_sub_lesson sl ON sl.id = eq.sub_lesson_id
		JOIN m_lesson l ON l.id = sl.lesson_id
		JOIN m_course co ON co.id = l.course_id
		WHERE ea.user_id IN ?
		  AND ea.is_approved_by_teacher = false
	`

	args := []interface{}{userIDs}

	if courseID > 0 {
		query += " AND co.id = ?"
		args = append(args, courseID)
	}

	query += " ORDER BY ea.updated_at DESC NULLS LAST, ea.created_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	err := repo.db.Raw(query, args...).Scan(&rows).Error
	return rows, err
}

func (repo *teacherDashboardRepository) FindCourseSubLessons(courseID int64) ([]adapter.TeacherSubLessonRow, error) {
	var rows []adapter.TeacherSubLessonRow

	err := repo.db.Raw(`
		SELECT sl.id,
		       sl.title,
		       l.title AS lesson_title
		FROM m_sub_lesson sl
		JOIN m_lesson l ON l.id = sl.lesson_id
		WHERE l.course_id = ?
		  AND sl.isactive = true
		ORDER BY l.position, sl.order_position, sl.id
	`, courseID).Scan(&rows).Error

	return rows, err
}

func (repo *teacherDashboardRepository) FindEnrolledCounts(classIDs []int64, courseID int64) ([]adapter.TeacherEnrolledRow, error) {
	var rows []adapter.TeacherEnrolledRow

	if len(classIDs) == 0 || courseID <= 0 {
		return rows, nil
	}

	err := repo.db.Raw(`
		SELECT u.class_id,
		       COUNT(DISTINCT u.id) AS enrolled
		FROM t_student_course sc
		JOIN users u ON u.id = sc.user_id
		WHERE u.class_id IN ?
		  AND sc.course_id = ?
		  AND sc.isactive = true
		  AND sc.deleted_at IS NULL
		  AND u.role = 'student'
		  AND u.isactive = true
		  AND u.deleted_at IS NULL
		GROUP BY u.class_id
	`, classIDs, courseID).Scan(&rows).Error

	return rows, err
}

func (repo *teacherDashboardRepository) FindCompletedCounts(classIDs []int64, courseID int64) ([]adapter.TeacherCompletedRow, error) {
	var rows []adapter.TeacherCompletedRow

	if len(classIDs) == 0 || courseID <= 0 {
		return rows, nil
	}

	err := repo.db.Raw(`
		SELECT u.class_id,
		       sp.sub_lesson_id,
		       COUNT(DISTINCT sp.user_id) AS completed
		FROM t_student_progress sp
		JOIN users u ON u.id = sp.user_id
		WHERE u.class_id IN ?
		  AND sp.course_id = ?
		  AND sp.status = 'completed'
		  AND u.role = 'student'
		  AND u.isactive = true
		  AND u.deleted_at IS NULL
		GROUP BY u.class_id, sp.sub_lesson_id
	`, classIDs, courseID).Scan(&rows).Error

	return rows, err
}
