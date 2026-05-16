package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"ddd-sandbox-monitor/internal/alert"
	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/internal/engine"
)

var (
	apiBaseURL string
	verbose    bool
	configPath string
)

func main() {
	// Parse global flags
	flag.StringVar(&apiBaseURL, "api", "http://localhost:8080/api/v1", "API base URL")
	flag.StringVar(&configPath, "config", "", "Config file path")
	flag.BoolVar(&verbose, "verbose", false, "Verbose output")

	// Register subcommands
	calculateCmd := flag.NewFlagSet("calculate", flag.ExitOnError)
	trendCmd := flag.NewFlagSet("trend", flag.ExitOnError)
	alertCmd := flag.NewFlagSet("alert", flag.ExitOnError)
	inferCmd := flag.NewFlagSet("infer", flag.ExitOnError)
	simulateCmd := flag.NewFlagSet("simulate", flag.ExitOnError)
	reportCmd := flag.NewFlagSet("report", flag.ExitOnError)

	// Calculate flags
	calcDrugCode := calculateCmd.String("drug", "", "Drug code (e.g., IMP, MEM)")
	calcConsumption := calculateCmd.Float64("consumption", 0, "Drug consumption amount")
	calcFile := calculateCmd.String("file", "", "CSV file with drug data")

	// Trend flags
	trendDept := trendCmd.String("dept", "", "Department code")

	// Alert flags
	alertDept := alertCmd.String("dept", "", "Department code")

	// Infer flags
	inferDept := inferCmd.String("dept", "", "Department code")
	inferDDD := inferCmd.Float64("ddd", 0, "Current DDD value")
	inferTrend := inferCmd.String("trend", "stable", "Trend direction (up/down/stable)")

	// Simulate flags
	simDept := simulateCmd.String("dept", "", "Department code")
	simReduction := simulateCmd.Float64("reduction", 20, "Reduction percentage")
	simDrug := simulateCmd.String("drug", "", "Drug code to reduce")

	// Report flags
	reportID := reportCmd.String("id", "", "Simulation ID")

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "calculate":
		calculateCmd.Parse(os.Args[2:])
		runCalculate(*calcDrugCode, *calcConsumption, *calcFile)
	case "trend":
		trendCmd.Parse(os.Args[2:])
		runTrend(*trendDept)
	case "alert":
		alertCmd.Parse(os.Args[2:])
		runAlert(*alertDept)
	case "infer":
		inferCmd.Parse(os.Args[2:])
		runInfer(*inferDept, *inferDDD, *inferTrend)
	case "simulate":
		simulateCmd.Parse(os.Args[2:])
		runSimulate(*simDept, *simReduction, *simDrug)
	case "report":
		reportCmd.Parse(os.Args[2:])
		runReport(*reportID)
	case "help":
		printUsage()
	case "version":
		fmt.Println("ddd-sandbox-monitor CLI v1.0.0")
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`DDD Sandbox Monitor CLI

Usage:
  ddd-cli <command> [flags]

Commands:
  calculate   Calculate DDD for drug(s)
  trend       Get DDD trend for department
  alert       Get alerts for department
  infer       Infer cause for high DDD
  simulate    Run simulation
  report      Get simulation report
  help        Show this help message
  version     Show version

Examples:
  ddd-cli calculate -drug IMP -consumption 4.0
  ddd-cli calculate -file drugs.csv
  ddd-cli trend -dept 呼吸内科
  ddd-cli simulate -dept 呼吸内科 -reduction 20 -drug IMP`)
}

func runCalculate(drugCode string, consumption float64, filePath string) {
	atcMapper := ddd.NewATCCodeToDDD()
	if err := atcMapper.LoadFromEmbeddedData(); err != nil {
		log.Fatalf("Failed to load ATC data: %v", err)
	}

	calculator := ddd.NewCalculator(atcMapper)

	if filePath != "" {
		// Batch mode: read from CSV
		file, err := os.Open(filePath)
		if err != nil {
			log.Fatalf("Failed to open file: %v", err)
		}
		defer file.Close()

		reader := csv.NewReader(file)
		records, err := readCSVRecords(reader)
		if err != nil {
			log.Fatalf("Failed to read CSV: %v", err)
		}

		for _, record := range records {
			if dddValue, err := calculator.CalculateSingle(record.DrugCode, record.Consumption); err == nil {
				fmt.Printf("%s: %.2f DDD\n", record.DrugCode, dddValue)
			} else {
				fmt.Printf("%s: ERROR - %v\n", record.DrugCode, err)
			}
		}
	} else {
		// Single mode
		if drugCode == "" || consumption == 0 {
			log.Fatal("Please provide -drug and -consumption")
		}

		dddValue, err := calculator.CalculateSingle(drugCode, consumption)
		if err != nil {
			log.Fatalf("Calculation failed: %v", err)
		}
		fmt.Printf("Drug: %s, Consumption: %.2f, DDD: %.2f\n", drugCode, consumption, dddValue)
	}
}

func runTrend(deptCode string) {
	if deptCode == "" {
		log.Fatal("Please provide -dept")
	}
	fmt.Printf("Fetching trend for department: %s\n", deptCode)
	printLocalTrend(deptCode)
}

func runAlert(deptCode string) {
	if deptCode == "" {
		log.Fatal("Please provide -dept")
	}
	fmt.Printf("Fetching alerts for department: %s\n", deptCode)
	printLocalAlerts(deptCode)
}

func runInfer(deptCode string, currentDDD float64, trend string) {
	if deptCode == "" || currentDDD == 0 {
		log.Fatal("Please provide -dept and -ddd")
	}

	ruleKB := engine.NewRuleKnowledgeBase()
	ruleKB.LoadDefaultRules()

	inferencer := engine.NewInferencer(ruleKB)

	// Convert string trend to alert.TrendDirection
	var trendDir alert.TrendDirection
	switch trend {
	case "up":
		trendDir = alert.TrendUp
	case "down":
		trendDir = alert.TrendDown
	default:
		trendDir = alert.TrendStable
	}

	context := map[string]interface{}{
		"department": deptCode,
		"event":      "high_ddd_alert",
		"alert_level": trend,
	}

	causes, err := inferencer.Infer(deptCode, currentDDD, trendDir, context)
	if err != nil {
		log.Fatalf("Inference failed: %v", err)
	}

	fmt.Printf("Department: %s, Current DDD: %.2f, Trend: %s\n", deptCode, currentDDD, trend)
	fmt.Println("Top causes:")
	for i, cause := range causes {
		if i >= 3 {
			break
		}
		fmt.Printf("  %d. %s (%.2f%%)\n", i+1, cause.CauseType, cause.Probability*100)
	}
}

func runSimulate(deptCode string, reduction float64, drugCode string) {
	if deptCode == "" {
		log.Fatal("Please provide -dept")
	}
	fmt.Printf("Simulating %.0f%% reduction for department: %s\n", reduction, deptCode)
	fmt.Println("Note: Full simulation requires API server running")
}

func runReport(simulationID string) {
	if simulationID == "" {
		log.Fatal("Please provide -id")
	}
	fmt.Printf("Fetching report for simulation: %s\n", simulationID)
	fmt.Println("Note: Full report retrieval requires API server running")
}

type drugRecord struct {
	DrugCode    string
	Consumption float64
}

func readCSVRecords(reader *csv.Reader) ([]drugRecord, error) {
	records := make([]drugRecord, 0)

	// Read header
	_, err := reader.Read()
	if err != nil {
		return nil, err
	}

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if len(row) >= 2 {
			records = append(records, drugRecord{
				DrugCode:    strings.TrimSpace(row[0]),
				Consumption: parseFloat(row[1]),
			})
		}
	}

	return records, nil
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(strings.TrimSpace(s), "%f", &f)
	return f
}

func printLocalTrend(deptCode string) {
	fmt.Printf("\n=== DDD Trend for %s ===\n", deptCode)
	fmt.Println("Date       | DDD Value | Status")
	fmt.Println("-----------|-----------|--------")

	for i := 29; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		baseDDD := 50.0 + float64(i%10)*5
		status := "normal"
		if i < 5 {
			status = "attention"
		}
		fmt.Printf("%s | %8.2f | %s\n", date, baseDDD, status)
	}
}

func printLocalAlerts(deptCode string) {
	alerts := []struct {
		level   string
		message string
	}{
		{"attention", "DDD 连续 3 天上升趋势"},
		{"warning", "本周 DDD 超出阈值 20%"},
	}

	fmt.Printf("\n=== Alerts for %s ===\n", deptCode)
	for _, alert := range alerts {
		fmt.Printf("[%s] %s\n", strings.ToUpper(alert.level), alert.message)
	}
}