package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Model struct {
	Id        string     `gorm:"primarykey;column:id;type:varchar(64)"`
	CreatedAt *time.Time `gorm:"column:created_at;type:timestamp"`
	UpdatedAt *time.Time `gorm:"column:updated_at;type:timestamp"`
}

func (m *Model) BeforeUpdate(db *gorm.DB) error {
	if m.UpdatedAt == nil {
		now := time.Now()
		m.UpdatedAt = &now
	}
	return nil
}

func (m *Model) BeforeCreate(db *gorm.DB) error {
	if m.Id == "" {
		newUUID, err := uuid.NewUUID()
		if err != nil {
			return err
		}
		m.Id = newUUID.String()
	}
	now := time.Now()
	if m.CreatedAt == nil {
		m.CreatedAt = &now
	}
	return nil
}
