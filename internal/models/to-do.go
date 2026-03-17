package models

import (
    "time"
)

type User struct {
    UserID      string `gorm:"primaryKey" json:"user_id"`
    Pseudo      string `gorm:"size:100;not null" json:"pseudo"`
    Email       string `gorm:"size:255;uniqueIndex;not null" json:"email"`
    PhoneNumber string `gorm:"size:20" json:"phone_number"`
}

type Todo struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Title       string    `gorm:"size:255;not null" json:"title"`
    Description string    `gorm:"type:text" json:"description"`
    IsCompleted bool      `gorm:"default:false" json:"is_completed"`
    FinalDay    time.Time `json:"final_day"`
    CreatedAt   time.Time `json:"created_at"`
    FinishAt    time.Time `json:"finish_at"`
    UserID      string    `json:"user_id"`
    User        User      `gorm:"foreignKey:UserID" json:"user"`
}