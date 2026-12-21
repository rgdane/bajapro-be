package seeders

import (
	"jk-api/internal/database/models"

	"gorm.io/gorm"
)

func SeedBadgeSettings(db *gorm.DB) error {
	var count int64
	db.Model(&models.MBadgeSettings{}).Count(&count)

	if count > 0 {
		return nil // biar tidak duplicate
	}

	badges := []models.MBadgeSettings{
		{
			Name:     "Warrior",
			Image:    "warrior.png",
			MinScore: 0,
			MaxScore: 150,
			IsActive: true,
		},
		{
			Name:     "Elite",
			Image:    "elite.png",
			MinScore: 151,
			MaxScore: 300,
			IsActive: true,
		},
		{
			Name:     "Master",
			Image:    "master.png",
			MinScore: 301,
			MaxScore: 450,
			IsActive: true,
		},
		{
			Name:     "Grandmaster",
			Image:    "grandmaster.png",
			MinScore: 451,
			MaxScore: 600,
			IsActive: true,
		},
		{
			Name:     "Epic",
			Image:    "epic.png",
			MinScore: 601,
			MaxScore: 750,
			IsActive: true,
		},
		{
			Name:     "King",
			Image:    "king.png",
			MinScore: 751,
			MaxScore: 900,
			IsActive: true,
		},
		{
			Name:     "Divine",
			Image:    "divine.png",
			MinScore: 901,
			MaxScore: 9999,
			IsActive: true,
		},
	}

	return db.Create(&badges).Error
}
