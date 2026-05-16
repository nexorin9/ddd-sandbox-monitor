package alert

import (
	"fmt"
	"time"

	"ddd-sandbox-monitor/pkg/models"
)

// Alert 警报结构
type Alert struct {
	Timestamp time.Time
	DeptCode string
	Level    models.AlertLevel
	Score    float64
	Message  string
}

// ThresholdConfig 阈值配置
type ThresholdConfig struct {
	Attention float64 // Z-Score 阈值，超过此值触发关注
	Warning   float64 // Z-Score 阈值，超过此值触发警告
	Severe    float64 // Z-Score 阈值，超过此值触发严重
}

// Detector 警报检测器
type Detector struct {
	config ThresholdConfig
}

// NewDetector 创建新的检测器
func NewDetector(config ThresholdConfig) *Detector {
	return &Detector{config: config}
}

// Detect 检测异常
func (d *Detector) Detect(points []models.TrendPoint, threshold float64) ([]Alert, error) {
	if len(points) == 0 {
		return nil, fmt.Errorf("no data points provided")
	}

	// 计算均值和标准差
	values := make([]float64, len(points))
	for i, p := range points {
		values[i] = p.DDDValue
	}

	mean := computeMean(values)
	stdDev := computeStdDev(values)

	if stdDev == 0 {
		// 如果标准差为0，所有值都相同，不触发警报
		return []Alert{}, nil
	}

	alerts := make([]Alert, 0, len(points))

	for _, point := range points {
		zScore := (point.DDDValue - mean) / stdDev

		// 如果超过阈值且为正异常（value > mean），生成警报
		if zScore > threshold && zScore > 0 {
			level := d.isAnomalous(zScore)
			score := min(1.0, zScore/threshold) // 归一化分数，基于threshold

			alert := Alert{
				Timestamp: point.Date,
				DeptCode:  point.DeptCode,
				Level:     level,
				Score:     score,
				Message:   d.formatMessage(point.DeptCode, point.DDDValue, zScore, level),
			}
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

// detectSingle 检测单个数据点
func (d *Detector) detectSingle(point models.TrendPoint, mean float64, stdDev float64) Alert {
	zScore := (point.DDDValue - mean) / stdDev
	level := d.isAnomalous(zScore)
	score := min(1.0, zScore/stdDev)

	return Alert{
		Timestamp: point.Date,
		DeptCode:  point.DeptCode,
		Level:     level,
		Score:     score,
		Message:   d.formatMessage(point.DeptCode, point.DDDValue, zScore, level),
	}
}

// isAnomalous 根据 Z-Score 判断警报级别
func (d *Detector) isAnomalous(zScore float64) models.AlertLevel {
	if zScore >= d.config.Severe {
		return models.AlertLevelSevere
	}
	if zScore >= d.config.Warning {
		return models.AlertLevelWarning
	}
	if zScore >= d.config.Attention {
		return models.AlertLevelAttention
	}
	return models.AlertLevelNormal
}

// formatMessage 格式化警报消息
func (d *Detector) formatMessage(deptCode string, value float64, zScore float64, level models.AlertLevel) string {
	return fmt.Sprintf("科室 %s DDD值异常: 当前值 %.2f, Z-Score: %.2f, 级别: %s",
		deptCode, value, zScore, level)
}

// GetThresholdConfig 获取阈值配置
func (d *Detector) GetThresholdConfig() ThresholdConfig {
	return d.config
}

// SetThresholdConfig 设置阈值配置
func (d *Detector) SetThresholdConfig(config ThresholdConfig) {
	d.config = config
}

// computeMean 计算均值
func computeMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// computeStdDev 计算标准差
func computeStdDev(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	mean := computeMean(values)
	sumSquared := 0.0
	for _, v := range values {
		diff := v - mean
		sumSquared += diff * diff
	}
	variance := sumSquared / float64(len(values))
	return sqrt(variance)
}

// sqrt 平方根
func sqrt(v float64) float64 {
	if v <= 0 {
		return 0
	}
	// 牛顿迭代法
	x := v
	for i := 0; i < 10; i++ {
		x = (x + v/x) / 2
	}
	return x
}

// min 取最小值
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}