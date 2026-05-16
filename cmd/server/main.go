package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ddd-sandbox-monitor/internal/alert"
	"ddd-sandbox-monitor/internal/api"
	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/internal/engine"
	"ddd-sandbox-monitor/internal/sandbox"
	"ddd-sandbox-monitor/pkg/models"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting DDD-Sandbox-Monitor server...")

	// Initialize ATC mapper with embedded data
	atcMapper := ddd.NewATCCodeToDDD()
	if err := atcMapper.LoadFromEmbeddedData(); err != nil {
		log.Printf("Warning: Failed to load embedded ATC data: %v", err)
	}

	// Load ATC data from CSV if available
	if err := atcMapper.LoadFromCSV("data/atc_ddd_mapping.csv"); err != nil {
		log.Printf("Warning: Failed to load ATC CSV data: %v", err)
	}

	// Initialize DDD calculator
	calculator := ddd.NewCalculator(atcMapper)

	// Initialize aggregator
	aggregator := ddd.NewAggregator(calculator)

	// Initialize trend detector with default thresholds
	detectorConfig := alert.ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}
	detector := alert.NewDetector(detectorConfig)

	// Initialize rule knowledge base
	ruleKB := engine.NewRuleKnowledgeBase()

	// Initialize inferencer
	inferencer := engine.NewInferencer(ruleKB)

	// Initialize simulator with calculator
	simulator := sandbox.NewSimulator(calculator)

	// Initialize optimizer
	optimizer := sandbox.NewOptimizer(calculator, atcMapper)

	// Initialize report generator
	reportGen := sandbox.NewReportGenerator("templates/training_report.md")

	// Set up global components
	api.Components = &api.AppComponents{
		Calculator:  calculator,
		Aggregator:  aggregator,
		Detector:    detector,
		Inferencer:  inferencer,
		Simulator:   simulator,
		Optimizer:   optimizer,
		ReportGen:   reportGen,
	}

	// Set up baseline data for simulator
	setupSimulatorBaselines(simulator)

	// Set up baselines for optimizer
	setupOptimizerBaselines(optimizer)

	// Set up inference contexts
	setupInferenceContexts(inferencer)

	// Set Gin to release mode in production
	gin.SetMode(gin.ReleaseMode)

	// Set up router
	router := api.SetupRouter()

	// Create HTTP server
	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Println("Server listening on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}

// setupSimulatorBaselines sets up baseline data for simulator testing
func setupSimulatorBaselines(sim *sandbox.Simulator) {
	// Create sample baseline data for respiratory department
	baselineRecords := make([]models.DDDRecord, 30)
	now := time.Now()

	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -29+i)
		baselineRecords[i] = models.DDDRecord{
			DrugCode:   "J01DH02",
			DeptCode:   "呼吸内科",
			Consumption: 50.0 + float64(i)*0.5, // Gradual increase
			RecordDate: date,
		}
	}

	sim.SetBaseline("呼吸内科", baselineRecords)

	// Create sample baseline for general surgery department
	surgeryRecords := make([]models.DDDRecord, 30)
	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -29+i)
		surgeryRecords[i] = models.DDDRecord{
			DrugCode:   "J01DH02",
			DeptCode:   "普外科",
			Consumption: 40.0,
			RecordDate: date,
		}
	}

	sim.SetBaseline("普外科", surgeryRecords)
}

// setupOptimizerBaselines sets up baseline data for optimizer
func setupOptimizerBaselines(opt *sandbox.Optimizer) {
	// Create sample baseline data for respiratory department
	baselineRecords := make([]models.DDDRecord, 30)
	now := time.Now()

	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -29+i)
		baselineRecords[i] = models.DDDRecord{
			DrugCode:   "J01DH02",
			DeptCode:   "呼吸内科",
			Consumption: 50.0 + float64(i)*0.5,
			RecordDate: date,
		}
	}

	opt.SetBaseline("呼吸内科", baselineRecords)

	// Create sample baseline for general surgery department
	surgeryRecords := make([]models.DDDRecord, 30)
	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -29+i)
		surgeryRecords[i] = models.DDDRecord{
			DrugCode:   "J01DH02",
			DeptCode:   "普外科",
			Consumption: 40.0,
			RecordDate: date,
		}
	}

	opt.SetBaseline("普外科", surgeryRecords)
}

// setupInferenceContexts sets up inference contexts for different departments
func setupInferenceContexts(inf *engine.Inferencer) {
	// Set historical baseline for respiratory department
	baseline := make([]float64, 30)
	for i := range baseline {
		baseline[i] = 45.0 + float64(i)*0.3
	}
	inf.SetHistoricalBaseline("呼吸内科", baseline)

	// Set surgical schedule for general surgery department
	surgicalSchedule := []engine.SurgicalInfo{
		{
			Date:          time.Now().AddDate(0, 0, 7),
			Type:          "普外科手术",
			InfectionRisk: 0.7,
			Department:    "普外科",
		},
	}
	inf.SetSurgicalSchedule("普外科", surgicalSchedule)
}

// GetPort returns the configured port or default 8080
func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		return "8080"
	}
	return port
}

// GetLogLevel returns the configured log level
func GetLogLevel() string {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		return "INFO"
	}
	return level
}

// ValidateConfig validates the server configuration
func ValidateConfig() error {
	port := GetPort()
	if port == "" {
		return fmt.Errorf("PORT cannot be empty")
	}
	return nil
}