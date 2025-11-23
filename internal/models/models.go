package models

import (
	"time"
)

// Question represents a question in the system
type Question struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Text      string    `json:"text" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	Answers   []Answer  `json:"answers,omitempty" gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE"`
}

// Answer represents an answer to a question
type Answer struct {
	ID         int       `json:"id" gorm:"primaryKey"`
	QuestionID int       `json:"question_id" gorm:"not null;index"`
	UserID     string    `json:"user_id" gorm:"not null;type:varchar(255)"`
	Text       string    `json:"text" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	Question   Question  `json:"question,omitempty" gorm:"foreignKey:QuestionID"`
}

// CreateQuestionRequest represents the request body for creating a question
type CreateQuestionRequest struct {
	Text string `json:"text" binding:"required"`
}

// CreateAnswerRequest represents the request body for creating an answer
type CreateAnswerRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Text   string `json:"text" binding:"required"`
}
