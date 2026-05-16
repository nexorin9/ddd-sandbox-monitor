package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"ddd-sandbox-monitor/internal/alert"
	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/internal/engine"
	"ddd-sandbox-monitor/internal/sandbox"
	"ddd-sandbox-monitor/pkg/models"

	"github.com/gin-gonic/gin"
)

// AppComponents holds references to all application components
type AppComponents struct {
	Calculator  *ddd.Calculator
	Aggregator  *ddd.Aggregator
	Detector    *alert.Detector
	Inferencer  *engine.Inferencer
	Simulator   *sandbox.Simulator
	Optimizer   *sandbox.Optimizer
	ReportGen   *sandbox.ReportGenerator
}

// Global components (will be initialized by main.go)
var Components *AppComponents

// simulationStore stores simulation results by ID
var simulationStore = make(map[string]*models.SimulationResult)

// corsMiddleware handles Cross-Origin Resource Sharing
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// loggingMiddleware logs incoming requests
func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		duration := time.Since(startTime)
		log.Printf("[%s] %s %s - %d - %v",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Status(),
			duration,
		)
	}
}

// healthCheckHandler handles health check requests
func healthCheckHandler(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "healthy",
		Version: "1.0.0",
	})
}

// calculateDDDHandler handles POST /api/v1/ddd/calculate
func calculateDDDHandler(c *gin.Context) {
	var req CalculateDDDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid request: " + err.Error(),
			Success: false,
		})
		return
	}

	if Components == nil || Components.Calculator == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "calculator not initialized",
			Success: false,
		})
		return
	}

	dddValue, err := Components.Calculator.CalculateSingle(req.DrugCode, req.Consumption)
	if err != nil {
		c.JSON(http.StatusOK, CalculateDDDResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CalculateDDDResponse{
		Success:    true,
		DDDValue:   dddValue,
		DrugCode:   req.DrugCode,
		Consumption: req.Consumption,
		Unit:       req.Unit,
	})
}

// getTrendHandler handles GET /api/v1/ddd/trend/:deptCode
func getTrendHandler(c *gin.Context) {
	deptCode := c.Param("deptCode")
	if deptCode == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "department code is required",
			Success: false,
		})
		return
	}

	granularity := c.DefaultQuery("granularity", "day")

	if Components == nil || Components.Aggregator == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "aggregator not initialized",
			Success: false,
		})
		return
	}

	// TODO: In real implementation, fetch records from database
	// For now, return empty trend data
	c.JSON(http.StatusOK, gin.H{
		"dept_code":  deptCode,
		"granularity": granularity,
		"trend_data": []models.TrendPoint{},
		"success":    true,
	})
}

// getAlertHandler handles GET /api/v1/alert/:deptCode
func getAlertHandler(c *gin.Context) {
	deptCode := c.Param("deptCode")
	if deptCode == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "department code is required",
			Success: false,
		})
		return
	}

	if Components == nil || Components.Detector == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "detector not initialized",
			Success: false,
		})
		return
	}

	// TODO: In real implementation, fetch trend points from database
	// For now, return empty alerts
	c.JSON(http.StatusOK, AlertResponse{
		Alerts: []AlertItem{},
		Count:  0,
	})
}

// inferCauseHandler handles POST /api/v1/infer
func inferCauseHandler(c *gin.Context) {
	var req InferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid request: " + err.Error(),
			Success: false,
		})
		return
	}

	if Components == nil || Components.Inferencer == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "inferencer not initialized",
			Success: false,
		})
		return
	}

	// Convert trend string to alert.TrendDirection
	var trend alert.TrendDirection
	switch req.Trend {
	case "up":
		trend = alert.TrendUp
	case "down":
		trend = alert.TrendDown
	default:
		trend = alert.TrendStable
	}

	causes, err := Components.Inferencer.Infer(req.DeptCode, req.CurrentDDD, trend, req.ExternalContext)
	if err != nil {
		c.JSON(http.StatusOK, InferResponse{
			Success:  false,
			DeptCode: req.DeptCode,
			Error:    err.Error(),
		})
		return
	}

	// Convert to CauseItem
	causeItems := make([]CauseItem, len(causes))
	for i, cause := range causes {
		causeItems[i] = CauseItem{
			CauseType:   string(cause.CauseType),
			Probability: cause.Probability,
			MatchedBy:   cause.MatchedBy,
			Weight:      cause.Weight,
		}
	}

	c.JSON(http.StatusOK, InferResponse{
		Success:  true,
		DeptCode: req.DeptCode,
		Causes:   causeItems,
	})
}

// simulateHandler handles POST /api/v1/simulate
func simulateHandler(c *gin.Context) {
	var req SimulateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid request: " + err.Error(),
			Success: false,
		})
		return
	}

	if Components == nil || Components.Simulator == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "simulator not initialized",
			Success: false,
		})
		return
	}

	// Convert to sandbox.ReductionPlan
	reductionPlan := sandbox.ReductionPlan{
		DrugCode:          req.Reduction.DrugCode,
		DrugName:          req.Reduction.DrugName,
		CurrentConsumption: req.Reduction.CurrentConsumption,
		ReducePercent:     req.Reduction.ReducePercent,
	}

	result, err := Components.Simulator.Simulate(req.DeptCode, reductionPlan)
	if err != nil {
		c.JSON(http.StatusOK, SimulateResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// Generate simulation ID and store result
	simulationID := fmt.Sprintf("sim_%d", time.Now().UnixNano())
	simulationStore[simulationID] = result

	c.JSON(http.StatusOK, SimulateResponse{
		SimulationID:       simulationID,
		OriginalDDD:        result.OriginalDDD,
		ModifiedDDD:        result.ModifiedDDD,
		ChangePercent:      result.ChangePercent,
		RecommendedAction: result.RecommendedAction,
		Success:            true,
	})
}

// getReportHandler handles GET /api/v1/report/:simulationId
func getReportHandler(c *gin.Context) {
	simulationID := c.Param("simulationId")
	if simulationID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "simulation ID is required",
			Success: false,
		})
		return
	}

	if Components == nil || Components.ReportGen == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "report generator not initialized",
			Success: false,
		})
		return
	}

	result, exists := simulationStore[simulationID]
	if !exists {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "simulation not found",
			Success: false,
		})
		return
	}

	// Generate report
	content, err := Components.ReportGen.GenerateReport(result, "科室", nil)
	if err != nil {
		c.JSON(http.StatusOK, ReportResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.Data(http.StatusOK, "text/markdown", content)
}

// ConvertToHTTPResponse converts an error to HTTP error response
func ConvertToHTTPResponse(err error) ErrorResponse {
	return ErrorResponse{
		Error:   err.Error(),
		Success: false,
	}
}

// MarshalJSONForLog marshals the request for logging
func MarshalJSONForLog(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("{\"error\": \"%v\"}", err)
	}
	return string(b)
}

// RequestLogger logs request details
func RequestLogger(level string, method string, path string, body []byte) {
	if len(body) > 0 {
		var buf bytes.Buffer
		json.Compact(&buf, body)
		log.Printf("[%s] %s %s - body: %s", level, method, path, buf.String())
	} else {
		log.Printf("[%s] %s %s", level, method, path)
	}
}