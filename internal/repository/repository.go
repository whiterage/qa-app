package repository

import (
	"qa-api/internal/models"

	"gorm.io/gorm"
)

// Repository handles all database operations
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new repository instance
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Question operations

// GetAllQuestions retrieves all questions from the database
func (r *Repository) GetAllQuestions() ([]models.Question, error) {
	var questions []models.Question
	err := r.db.Find(&questions).Error
	return questions, err
}

// GetQuestionByID retrieves a question by ID with all its answers
func (r *Repository) GetQuestionByID(id int) (*models.Question, error) {
	var question models.Question
	err := r.db.Preload("Answers").First(&question, id).Error
	if err != nil {
		return nil, err
	}
	return &question, nil
}

// CreateQuestion creates a new question in the database
func (r *Repository) CreateQuestion(question *models.Question) error {
	return r.db.Create(question).Error
}

// DeleteQuestion deletes a question by ID (cascade delete handled by DB)
func (r *Repository) DeleteQuestion(id int) error {
	return r.db.Delete(&models.Question{}, id).Error
}

// QuestionExists checks if a question with the given ID exists
func (r *Repository) QuestionExists(id int) (bool, error) {
	var count int64
	err := r.db.Model(&models.Question{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Answer operations

// GetAnswerByID retrieves an answer by ID
func (r *Repository) GetAnswerByID(id int) (*models.Answer, error) {
	var answer models.Answer
	err := r.db.First(&answer, id).Error
	if err != nil {
		return nil, err
	}
	return &answer, nil
}

// CreateAnswer creates a new answer in the database
func (r *Repository) CreateAnswer(answer *models.Answer) error {
	return r.db.Create(answer).Error
}

// DeleteAnswer deletes an answer by ID
func (r *Repository) DeleteAnswer(id int) error {
	return r.db.Delete(&models.Answer{}, id).Error
}

