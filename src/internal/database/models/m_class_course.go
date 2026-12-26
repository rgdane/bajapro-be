package models

import "time"

type MClassCourse struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID   int64     `gorm:"column:class_id;not null;uniqueIndex:uq_class_course" json:"class_id"`
	CourseID  int64     `gorm:"column:course_id;not null;uniqueIndex:uq_class_course" json:"course_id"`
	IsActive  bool      `gorm:"column:isactive;default:true" json:"isactive"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (*MClassCourse) TableName() string {
	return "m_class_course"
}
