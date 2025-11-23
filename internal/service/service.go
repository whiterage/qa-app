package service

import (
	"errors"
	"qa-api/internal/models"
	"qa-api/internal/repository"
)

// Service handles business logic
type Service struct {
	repo *repository.Repository
}

// NewService creates a new service instance
func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// Question operations

// GetAllQuestions retrieves all questions
func (s *Service) GetAllQuestions() ([]models.Question, error) {
	return s.repo.GetAllQuestions()
}

// GetQuestionByID retrieves a question by ID with all answers
func (s *Service) GetQuestionByID(id int) (*models.Question, error) {
	return s.repo.GetQuestionByID(id)
}

// CreateQuestion creates a new question
func (s *Service) CreateQuestion(req *models.CreateQuestionRequest) (*models.Question, error) {
	if req.Text == "" {
		return nil, errors.New("question text cannot be empty")
	}

	question := &models.Question{
		Text: req.Text,
	}

	err := s.repo.CreateQuestion(question)
	if err != nil {
		return nil, err
	}

	return question, nil
}

// DeleteQuestion deletes a question by ID
func (s *Service) DeleteQuestion(id int) error {
	exists, err := s.repo.QuestionExists(id)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("question not found")
	}

	return s.repo.DeleteQuestion(id)
}

// Answer operations

// GetAnswerByID retrieves an answer by ID
func (s *Service) GetAnswerByID(id int) (*models.Answer, error) {
	return s.repo.GetAnswerByID(id)
}

// CreateAnswer creates a new answer for a question
func (s *Service) CreateAnswer(questionID int, req *models.CreateAnswerRequest) (*models.Answer, error) {
	if req.Text == "" {
		return nil, errors.New("answer text cannot be empty")
	}
	if req.UserID == "" {
		return nil, errors.New("user_id cannot be empty")
	}

	// Check if question exists
	exists, err := s.repo.QuestionExists(questionID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("question not found")
	}

	answer := &models.Answer{
		QuestionID: questionID,
		UserID:     req.UserID,
		Text:       req.Text,
	}

	err = s.repo.CreateAnswer(answer)
	if err != nil {
		return nil, err
	}

	return answer, nil
}

// DeleteAnswer deletes an answer by ID
func (s *Service) DeleteAnswer(id int) error {
	exists, err := s.repo.GetAnswerByID(id)
	if err != nil {
		return errors.New("answer not found")
	}
	if exists == nil {
		return errors.New("answer not found")
	}

	return s.repo.DeleteAnswer(id)
}
