package api

import (
	"github.com/gin-gonic/gin"
)

// Request/Response structures

type CalculateDDDRequest struct {
	DrugCode    string  `json:"drug_code" binding:"required"`
	Consumption float64 `json:"consumption" binding:"required"`
	Unit        string  `json:"unit"`
}

type CalculateDDDResponse struct {
	DDDValue   float64 `json:"ddd_value"`
	DrugCode   string  `json:"drug_code"`
	Consumption float64 `json:"consumption"`
	Unit       string  `json:"unit"`
	Success    bool    `json:"success"`
	Error      string  `json:"error,omitempty"`
}

type TrendRequest struct {
	DeptCode   string `json:"dept_code" binding:"required"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Granularity string `json:"granularity"`
}

type AlertResponse struct {
	Alerts []AlertItem `json:"alerts"`
	Count  int         `json:"count"`
}

type AlertItem struct {
	Timestamp string  `json:"timestamp"`
	DeptCode  string  `json:"dept_code"`
	Level     string  `json:"level"`
	Score     float64 `json:"score"`
	Message   string  `json:"message"`
}

type InferRequest struct {
	DeptCode        string                 `json:"dept_code" binding:"required"`
	CurrentDDD      float64                `json:"current_ddd" binding:"required"`
	Trend           string                 `json:"trend"`
	ExternalContext map[string]interface{} `json:"external_context"`
}

type InferResponse struct {
	Causes   []CauseItem `json:"causes"`
	DeptCode string      `json:"dept_code"`
	Success  bool        `json:"success"`
	Error    string      `json:"error,omitempty"`
}

type CauseItem struct {
	CauseType   string  `json:"cause_type"`
	Probability float64 `json:"probability"`
	MatchedBy   string  `json:"matched_by"`
	Weight      float64 `json:"weight"`
}

type SimulateRequest struct {
	DeptCode  string          `json:"dept_code" binding:"required"`
	Reduction ReductionPlanDTO `json:"reduction" binding:"required"`
}

type ReductionPlanDTO struct {
	DrugCode          string  `json:"drug_code" binding:"required"`
	DrugName          string  `json:"drug_name"`
	CurrentConsumption float64 `json:"current_consumption"`
	ReducePercent     float64 `json:"reduce_percent" binding:"required"`
}

type SimulateResponse struct {
	SimulationID   string  `json:"simulation_id"`
	OriginalDDD    float64 `json:"original_ddd"`
	ModifiedDDD    float64 `json:"modified_ddd"`
	ChangePercent  float64 `json:"change_percent"`
	RecommendedAction string `json:"recommended_action"`
	Success        bool    `json:"success"`
	Error          string  `json:"error,omitempty"`
}

type ReportResponse struct {
	ReportID    string `json:"report_id"`
	ContentType string `json:"content_type"`
	Content     []byte `json:"content,omitempty"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Success bool   `json:"success"`
}

// SetupRouter configures and returns the Gin router with all API routes
func SetupRouter() *gin.Engine {
	router := gin.Default()

	// Configure CORS middleware
	router.Use(corsMiddleware())

	// Configure logging middleware
	router.Use(loggingMiddleware())

	// Health check endpoint
	router.GET("/health", healthCheckHandler)

	// API v1 group
	v1 := router.Group("/api/v1")
	{
		// DDD calculation routes
		ddd := v1.Group("/ddd")
		{
			ddd.POST("/calculate", calculateDDDHandler)
			ddd.GET("/trend/:deptCode", getTrendHandler)
		}

		// Alert routes
		alert := v1.Group("/alert")
		{
			alert.GET("/:deptCode", getAlertHandler)
		}

		// Inference routes
		v1.POST("/infer", inferCauseHandler)

		// Simulation routes
		v1.POST("/simulate", simulateHandler)

		// Report routes
		v1.GET("/report/:simulationId", getReportHandler)
	}

	return router
}