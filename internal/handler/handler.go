package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"qa-api/internal/models"
	"qa-api/internal/service"
	"strconv"

	"github.com/gorilla/mux"
)

// Handler handles HTTP requests
type Handler struct {
	service *service.Service
}

// NewHandler creates a new handler instance
func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all routes
func (h *Handler) RegisterRoutes(router *mux.Router) {
	// Question routes
	router.HandleFunc("/questions/", h.GetAllQuestions).Methods("GET")
	router.HandleFunc("/questions/", h.CreateQuestion).Methods("POST")
	router.HandleFunc("/questions/{id}", h.GetQuestionByID).Methods("GET")
	router.HandleFunc("/questions/{id}", h.DeleteQuestion).Methods("DELETE")

	// Answer routes
	router.HandleFunc("/questions/{id}/answers/", h.CreateAnswer).Methods("POST")
	router.HandleFunc("/answers/{id}", h.GetAnswerByID).Methods("GET")
	router.HandleFunc("/answers/{id}", h.DeleteAnswer).Methods("DELETE")
}

// Question handlers

// GetAllQuestions handles GET /questions/
func (h *Handler) GetAllQuestions(w http.ResponseWriter, r *http.Request) {
	questions, err := h.service.GetAllQuestions()
	if err != nil {
		log.Printf("Error getting questions: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, questions)
}

// CreateQuestion handles POST /questions/
func (h *Handler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	var req models.CreateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	question, err := h.service.CreateQuestion(&req)
	if err != nil {
		log.Printf("Error creating question: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusCreated, question)
}

// GetQuestionByID handles GET /questions/{id}
func (h *Handler) GetQuestionByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromPath(r, "id")
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	question, err := h.service.GetQuestionByID(id)
	if err != nil {
		log.Printf("Error getting question: %v", err)
		http.Error(w, "Question not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, question)
}

// DeleteQuestion handles DELETE /questions/{id}
func (h *Handler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromPath(r, "id")
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteQuestion(id)
	if err != nil {
		log.Printf("Error deleting question: %v", err)
		if err.Error() == "question not found" {
			http.Error(w, "Question not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Answer handlers

// CreateAnswer handles POST /questions/{id}/answers/
func (h *Handler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	questionID, err := getIDFromPath(r, "id")
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	var req models.CreateAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	answer, err := h.service.CreateAnswer(questionID, &req)
	if err != nil {
		log.Printf("Error creating answer: %v", err)
		if err.Error() == "question not found" {
			http.Error(w, "Question not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, http.StatusCreated, answer)
}

// GetAnswerByID handles GET /answers/{id}
func (h *Handler) GetAnswerByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromPath(r, "id")
	if err != nil {
		http.Error(w, "Invalid answer ID", http.StatusBadRequest)
		return
	}

	answer, err := h.service.GetAnswerByID(id)
	if err != nil {
		log.Printf("Error getting answer: %v", err)
		http.Error(w, "Answer not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, answer)
}

// DeleteAnswer handles DELETE /answers/{id}
func (h *Handler) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromPath(r, "id")
	if err != nil {
		http.Error(w, "Invalid answer ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteAnswer(id)
	if err != nil {
		log.Printf("Error deleting answer: %v", err)
		if err.Error() == "answer not found" {
			http.Error(w, "Answer not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper functions

func getIDFromPath(r *http.Request, key string) (int, error) {
	vars := mux.Vars(r)
	idStr := vars[key]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

