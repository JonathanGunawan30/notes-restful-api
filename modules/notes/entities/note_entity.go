package entities

import "time"

type Note struct {
	Id        int       `json:"id" gorm:"column:id;primary_key;autoIncrement"`
	Title     string    `json:"title" gorm:"column:title;size:255;not null"`
	Content   string    `json:"content" gorm:"column:content;not null;type:text"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Note) TableName() string {
	return "notes"
}
