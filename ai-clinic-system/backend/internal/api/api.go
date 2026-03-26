package api

import (
	"log"
	"net/http"

	"ai-clinic-system/internal/db"
	"ai-clinic-system/internal/llm"
	"github.com/gin-gonic/gin"
)

type Server struct {
	router *gin.Engine
	db     *db.Database
	llm    *llm.LLMClient
}

func NewServer(database *db.Database, llmClient *llm.LLMClient) *Server {
	router := gin.Default()
	
	// CORS config
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	server := &Server{
		router: router,
		db:     database,
		llm:    llmClient,
	}

	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/patients", s.handleGetPatients)
		v1.POST("/visits", s.handleCreateVisit)
		v1.GET("/visits/:id", s.handleGetVisitDetails)
	}
}

func (s *Server) Start(address string) error {
	log.Printf("Starting server on %s", address)
	return s.router.Run(address)
}

func (s *Server) handleGetPatients(c *gin.Context) {
	patients, err := s.db.GetPatients()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, patients)
}

type CreateVisitRequest struct {
	PatientID       string  `json:"patient_id" binding:"required"`
	RawInput        string  `json:"raw_input" binding:"required"`
	ConsultationFee float64 `json:"consultation_fee"`
}

func (s *Server) handleCreateVisit(c *gin.Context) {
	var req CreateVisitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. LLM parsing
	parsedData, err := s.llm.ParseClinicNote(c.Request.Context(), req.RawInput)
	if err != nil {
		log.Printf("LLM parse error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse notes with AI"})
		return
	}

	// 2. Create Visit
	if req.ConsultationFee == 0 {
		req.ConsultationFee = 100.0 // default
	}
	visitID, err := s.db.CreateVisit(req.PatientID, req.RawInput, req.ConsultationFee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create visit record"})
		return
	}

	// 3. Process records and generate bill
	bill, err := s.db.ProcessParsedData(c.Request.Context(), visitID, req.ConsultationFee, parsedData)
	if err != nil {
		log.Printf("Process data error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process records and bill"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Visit processed successfully",
		"visit_id": visitID,
		"bill":     bill,
		"parsed_data": parsedData,
	})
}

func (s *Server) handleGetVisitDetails(c *gin.Context) {
	id := c.Param("id")
	details, err := s.db.GetVisitDetails(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Visit not found"})
		return
	}
	c.JSON(http.StatusOK, details)
}
