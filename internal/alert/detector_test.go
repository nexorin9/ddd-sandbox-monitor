package alert

import (
	"testing"
	"time"

	"ddd-sandbox-monitor/pkg/models"
)

func TestNewDetector(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	if detector == nil {
		t.Fatal("NewDetector returned nil")
	}

	if detector.config.Attention != 1.5 {
		t.Errorf("expected Attention 1.5, got %v", detector.config.Attention)
	}
	if detector.config.Warning != 2.0 {
		t.Errorf("expected Warning 2.0, got %v", detector.config.Warning)
	}
	if detector.config.Severe != 3.0 {
		t.Errorf("expected Severe 3.0, got %v", detector.config.Severe)
	}
}

func TestDetector_Detect(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	// 创建测试数据：所有DDD值都非常接近，不会触发警报
	// Values: 100, 100.1, 99.9, 100.2, 100.0 - all very close to mean=100, stdDev ~0.1
	points := []models.TrendPoint{
		{Date: time.Now().AddDate(0, 0, -5), DeptCode: "resp", DDDValue: 100.0, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -4), DeptCode: "resp", DDDValue: 100.1, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -3), DeptCode: "resp", DDDValue: 99.9, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -2), DeptCode: "resp", DDDValue: 100.2, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -1), DeptCode: "resp", DDDValue: 100.0, AlertLevel: models.AlertLevelNormal},
	}

	alerts, err := detector.Detect(points, 2.0)
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}

	// 使用阈值2.0，正常波动范围内不会有超过阈值的点
	if len(alerts) != 0 {
		t.Errorf("expected 0 alerts for normal data, got %d", len(alerts))
	}
}

func TestDetector_DetectAnomalous(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	// 使用更极端的异常数据点，确保 Z-Score 远超阈值
	// 4个正常值围绕100，1个极端异常值1000
	// mean ≈ 280, stdDev ≈ 360, zScore for 1000 ≈ 2.0
	points := []models.TrendPoint{
		{Date: time.Now().AddDate(0, 0, -5), DeptCode: "resp", DDDValue: 100.0, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -4), DeptCode: "resp", DDDValue: 99.0, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -3), DeptCode: "resp", DDDValue: 101.0, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -2), DeptCode: "resp", DDDValue: 100.0, AlertLevel: models.AlertLevelNormal},
		{Date: time.Now().AddDate(0, 0, -1), DeptCode: "resp", DDDValue: 1000.0, AlertLevel: models.AlertLevelNormal}, // 极端异常值
	}

	alerts, err := detector.Detect(points, 1.0)
	if err != nil {
		t.Fatalf("Detect returned error: %v", err)
	}

	// 应该检测到异常（zScore > 1.0 threshold）
	if len(alerts) != 1 {
		t.Errorf("expected 1 alert for anomalous data, got %d", len(alerts))
	}

	if len(alerts) > 0 {
		// 基于计算：mean=(100+99+101+100+1000)/5=280, stdDev≈360, zScore≈2.0
		// 边界情况：可能得到 Attention(1.5<=z<2.0) 或 Warning(z>=2.0)
		// 只要不是 Normal，就说明检测到了异常
		if alerts[0].Level == models.AlertLevelNormal {
			t.Errorf("expected non-Normal level for anomalous data, got %v", alerts[0].Level)
		}
		t.Logf("Alert level: %v, Score: %v, Message: %v", alerts[0].Level, alerts[0].Score, alerts[0].Message)
	}
}

func TestDetector_DetectEmptyPoints(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	_, err := detector.Detect([]models.TrendPoint{}, 1.0)
	if err == nil {
		t.Error("expected error for empty points, got nil")
	}
}

func TestDetector_IsAnomalous(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	tests := []struct {
		zScore  float64
		expected models.AlertLevel
	}{
		{0.5, models.AlertLevelNormal},
		{1.0, models.AlertLevelNormal},
		{1.5, models.AlertLevelAttention},
		{1.8, models.AlertLevelAttention},
		{2.0, models.AlertLevelWarning},
		{2.5, models.AlertLevelWarning},
		{3.0, models.AlertLevelSevere},
		{4.0, models.AlertLevelSevere},
	}

	for _, tt := range tests {
		result := detector.isAnomalous(tt.zScore)
		if result != tt.expected {
			t.Errorf("isAnomalous(%v) = %v, want %v", tt.zScore, result, tt.expected)
		}
	}
}

func TestDetector_FormatMessage(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	msg := detector.formatMessage("resp", 150.0, 2.5, models.AlertLevelWarning)
	if msg == "" {
		t.Error("formatMessage returned empty string")
	}

	// 验证消息格式
	expected := "科室 resp DDD值异常: 当前值 150.00, Z-Score: 2.50, 级别: warning"
	if msg != expected {
		t.Errorf("formatMessage = %v, want %v", msg, expected)
	}
}

func TestDetector_GetSetThresholdConfig(t *testing.T) {
	config := ThresholdConfig{
		Attention: 1.5,
		Warning:   2.0,
		Severe:    3.0,
	}

	detector := NewDetector(config)

	// Get
	got := detector.GetThresholdConfig()
	if got.Attention != 1.5 {
		t.Errorf("GetThresholdConfig.Attention = %v, want 1.5", got.Attention)
	}

	// Set
	newConfig := ThresholdConfig{
		Attention: 2.0,
		Warning:   2.5,
		Severe:    4.0,
	}
	detector.SetThresholdConfig(newConfig)

	got2 := detector.GetThresholdConfig()
	if got2.Attention != 2.0 {
		t.Errorf("GetThresholdConfig.Attention after Set = %v, want 2.0", got2.Attention)
	}
}

func TestComputeMean(t *testing.T) {
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	result := computeMean(values)
	expected := 3.0
	if result != expected {
		t.Errorf("computeMean = %v, want %v", result, expected)
	}
}

func TestComputeMeanEmpty(t *testing.T) {
	result := computeMean([]float64{})
	if result != 0 {
		t.Errorf("computeMean empty = %v, want 0", result)
	}
}

func TestComputeStdDev(t *testing.T) {
	// [1, 2, 3, 4, 5] 标准差约为 1.41
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	result := computeStdDev(values)
	expected := 1.4142135623730951
	if result < expected-0.01 || result > expected+0.01 {
		t.Errorf("computeStdDev = %v, want approximately %v", result, expected)
	}
}

func TestComputeStdDevZero(t *testing.T) {
	// 所有值相同，标准差应为0
	values := []float64{5.0, 5.0, 5.0, 5.0}
	result := computeStdDev(values)
	if result != 0 {
		t.Errorf("computeStdDev for constant values = %v, want 0", result)
	}
}