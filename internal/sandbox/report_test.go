package sandbox

import (
	"strings"
	"testing"

	"ddd-sandbox-monitor/pkg/models"
)

func TestReportGenerator_GenerateReport(t *testing.T) {
	g := NewReportGenerator("")

	simResult := &models.SimulationResult{
		OriginalDDD:      150.0,
		ModifiedDDD:      80.0,
		ChangePercent:    -46.67,
		RecommendedAction: "建议减少亚胺培南 30%，预计DDD从 150.00 降至 80.00",
	}

	causes := []models.PossibleCause{
		{Cause: "手术感染", Probability: 0.6},
		{Cause: "数据误填", Probability: 0.25},
		{Cause: "新医生开错", Probability: 0.15},
	}

	content, err := g.GenerateReport(simResult, "呼吸内科", causes)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	if len(content) == 0 {
		t.Fatal("Generated content is empty")
	}

	// Verify content contains expected sections
	reportStr := string(content)

	// Check title
	if !strings.Contains(reportStr, "抗菌药物使用演练培训报告") {
		t.Error("Report should contain title")
	}

	// Check department name
	if !strings.Contains(reportStr, "呼吸内科") {
		t.Error("Report should contain department name")
	}

	// Check original DDD value
	if !strings.Contains(reportStr, "150.00") {
		t.Error("Report should contain original DDD value")
	}

	// Check modified DDD value
	if !strings.Contains(reportStr, "80.00") {
		t.Error("Report should contain modified DDD value")
	}

	// Check causes
	if !strings.Contains(reportStr, "手术感染") {
		t.Error("Report should contain cause: 手术感染")
	}
	if !strings.Contains(reportStr, "60.0%") && !strings.Contains(reportStr, "60%") {
		// Probability 0.6 should be displayed as 60%
		t.Error("Report should contain formatted probability for 手术感染")
	}

	// Check training points section
	if !strings.Contains(reportStr, "DDD 监测重要性") {
		t.Error("Report should contain training points section")
	}

	// Check signature table
	if !strings.Contains(reportStr, "临床药师") {
		t.Error("Report should contain signature table with 临床药师")
	}
}

func TestReportGenerator_FormatMarkdownReport(t *testing.T) {
	g := NewReportGenerator("")

	simResult := &models.SimulationResult{
		OriginalDDD:      100.0,
		ModifiedDDD:      70.0,
		ChangePercent:    -30.0,
		RecommendedAction: "建议减少美罗培南 20%",
	}

	causes := []models.PossibleCause{
		{Cause: "季节性因素", Probability: 0.5},
		{Cause: "医生变更", Probability: 0.5},
	}

	data := ReportTemplate{
		Title:           "测试报告",
		DepartmentName:  "测试科室",
		GeneratedDate:   "2024-01-01",
		SimulationResult: simResult,
		CauseAnalysis:   causes,
	}

	content, err := g.formatMarkdownReport(data)
	if err != nil {
		t.Fatalf("formatMarkdownReport failed: %v", err)
	}

	reportStr := string(content)

	// Verify template structure
	if !strings.Contains(reportStr, "测试报告") {
		t.Error("Report should contain custom title")
	}
	if !strings.Contains(reportStr, "测试科室") {
		t.Error("Report should contain custom department name")
	}
	if !strings.Contains(reportStr, "100.00") {
		t.Error("Report should contain original DDD")
	}
	if !strings.Contains(reportStr, "70.00") {
		t.Error("Report should contain modified DDD")
	}
}

func TestReportGenerator_GeneratePDF(t *testing.T) {
	g := NewReportGenerator("")

	_, err := g.generatePDF([]byte("test content"))
	if err == nil {
		t.Error("generatePDF should return error when pandoc is not available")
	}

	if !strings.Contains(err.Error(), "pandoc") {
		t.Error("Error message should mention pandoc requirement")
	}
}

func TestReportGenerator_SaveToFile(t *testing.T) {
	g := NewReportGenerator("")

	// SaveToFile is a stub - just verify it doesn't panic
	err := g.SaveToFile([]byte("test content"), "/tmp/test.md")
	if err != nil {
		t.Errorf("SaveToFile should not return error for stub: %v", err)
	}
}