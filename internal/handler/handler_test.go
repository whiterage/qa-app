package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"qa-api/internal/models"
	"qa-api/internal/repository"
	"qa-api/internal/service"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database")
	}

	// Auto migrate for testing
	db.AutoMigrate(&models.Question{}, &models.Answer{})

	return db
}

func setupTestHandler() *Handler {
	db := setupTestDB()
	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	return NewHandler(svc)
}

func TestCreateQuestion(t *testing.T) {
	h := setupTestHandler()
	router := mux.NewRouter()
	h.RegisterRoutes(router)

	reqBody := models.CreateQuestionRequest{
		Text: "What is Go?",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var question models.Question
	err := json.Unmarshal(w.Body.Bytes(), &question)
	assert.NoError(t, err)
	assert.Equal(t, "What is Go?", question.Text)
	assert.NotZero(t, question.ID)
}

func TestGetAllQuestions(t *testing.T) {
	h := setupTestHandler()
	router := mux.NewRouter()
	h.RegisterRoutes(router)

	// Create a question first
	reqBody := models.CreateQuestionRequest{Text: "Test Question"}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Get all questions
	req = httptest.NewRequest("GET", "/questions/", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var questions []models.Question
	err := json.Unmarshal(w.Body.Bytes(), &questions)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(questions), 1)
}

func TestGetQuestionByID(t *testing.T) {
	h := setupTestHandler()
	router := mux.NewRouter()
	h.RegisterRoutes(router)

	// Create a question first
	reqBody := models.CreateQuestionRequest{Text: "Test Question"}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createdQuestion models.Question
	json.Unmarshal(w.Body.Bytes(), &createdQuestion)

	// Get question by ID
	req = httptest.NewRequest("GET", "/questions/"+strconv.Itoa(createdQuestion.ID), nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var question models.Question
	err := json.Unmarshal(w.Body.Bytes(), &question)
	assert.NoError(t, err)
	assert.Equal(t, createdQuestion.ID, question.ID)
	assert.Equal(t, "Test Question", question.Text)
}

func TestCreateAnswer(t *testing.T) {
	h := setupTestHandler()
	router := mux.NewRouter()
	h.RegisterRoutes(router)

	// Create a question first
	reqBody := models.CreateQuestionRequest{Text: "Test Question"}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createdQuestion models.Question
	json.Unmarshal(w.Body.Bytes(), &createdQuestion)

	// Create an answer
	answerBody := models.CreateAnswerRequest{
		UserID: "user-123",
		Text:   "This is an answer",
	}
	jsonBody, _ = json.Marshal(answerBody)
	req = httptest.NewRequest("POST", "/questions/"+strconv.Itoa(createdQuestion.ID)+"/answers/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var answer models.Answer
	err := json.Unmarshal(w.Body.Bytes(), &answer)
	assert.NoError(t, err)
	assert.Equal(t, "user-123", answer.UserID)
	assert.Equal(t, "This is an answer", answer.Text)
	assert.Equal(t, createdQuestion.ID, answer.QuestionID)
}

func TestDeleteQuestion(t *testing.T) {
	h := setupTestHandler()
	router := mux.NewRouter()
	h.RegisterRoutes(router)

	// Create a question first
	reqBody := models.CreateQuestionRequest{Text: "Test Question"}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	var createdQuestion models.Question
	json.Unmarshal(w.Body.Bytes(), &createdQuestion)

	// Delete the question
	req = httptest.NewRequest("DELETE", "/questions/"+strconv.Itoa(createdQuestion.ID), nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	// Verify question is deleted
	req = httptest.NewRequest("GET", "/questions/"+strconv.Itoa(createdQuestion.ID), nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

