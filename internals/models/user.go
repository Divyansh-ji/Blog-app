package models

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"type:varchar(100);not null"`
	Email     string    `json:"email" gorm:"type:varchar(100);unique;not null"`
	Password  string    `json:"-" gorm:"not null"`
	Posts     []Post    `json:"posts,omitempty" gorm:"foreignKey:AuthorID;references:ID"`
	Comments  []Comment `json:"comments,omitempty" gorm:"foreignKey:AuthorID;references:ID"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
