package alert

import (
	"errors"
	"math"
	"time"
)

// TrendDirection represents the direction of DDD trend
type TrendDirection int

const (
	TrendStable TrendDirection = iota
	TrendUp
	TrendDown
)

// String returns string representation of TrendDirection
func (t TrendDirection) String() string {
	switch t {
	case TrendUp:
		return "up"
	case TrendDown:
		return "down"
	default:
		return "stable"
	}
}

// TrendStats holds statistical data for trend analysis
type TrendStats struct {
	Mean     float64
	StdDev   float64
	Min      float64
	Max      float64
	Direction TrendDirection
}

// TrendPoint represents a single data point in the DDD trend (local type for this package)
type TrendPoint struct {
	Date     time.Time
	DDDValue float64
}

// ComputeMovingAverage calculates the moving average for a given window size
func ComputeMovingAverage(points []TrendPoint, window int) ([]float64, error) {
	if window <= 0 {
		return nil, errors.New("window size must be positive")
	}
	if len(points) == 0 {
		return nil, errors.New("points slice is empty")
	}

	result := make([]float64, 0, len(points))
	for i := 0; i < len(points); i++ {
		start := i - window + 1
		if start < 0 {
			start = 0
		}
		sum := 0.0
		count := 0
		for j := start; j <= i; j++ {
			sum += points[j].DDDValue
			count++
		}
		result = append(result, sum/float64(count))
	}
	return result, nil
}

// ComputeStandardDeviation calculates the standard deviation of a slice of floats
func ComputeStandardDeviation(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mean := 0.0
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))

	variance := 0.0
	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(values))

	return math.Sqrt(variance)
}

// DetectTrendDirection determines the trend direction based on data points
func DetectTrendDirection(points []TrendPoint) TrendDirection {
	if len(points) < 2 {
		return TrendStable
	}

	// Use linear regression to determine trend
	n := float64(len(points))
	sumX := 0.0
	sumY := 0.0
	sumXY := 0.0
	sumX2 := 0.0

	for i, p := range points {
		x := float64(i)
		y := p.DDDValue
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	// Calculate slope using least squares
	denominator := n*sumX2 - sumX*sumX
	if denominator == 0 {
		return TrendStable
	}

	slope := (n*sumXY - sumX*sumY) / denominator

	// Threshold for determining trend direction
	if slope > 0.5 {
		return TrendUp
	} else if slope < -0.5 {
		return TrendDown
	}
	return TrendStable
}

// ComputeZScore calculates the Z-score for a value given mean and standard deviation
func ComputeZScore(value float64, mean float64, stdDev float64) float64 {
	if stdDev == 0 {
		return 0
	}
	return (value - mean) / stdDev
}

// ComputeTrendStats calculates comprehensive statistics for trend analysis
func ComputeTrendStats(points []TrendPoint) (TrendStats, error) {
	if len(points) == 0 {
		return TrendStats{}, errors.New("points slice is empty")
	}

	values := make([]float64, len(points))
	for i, p := range points {
		values[i] = p.DDDValue
	}

	mean := 0.0
	minVal := values[0]
	maxVal := values[0]
	for _, v := range values {
		mean += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	mean /= float64(len(points))

	stdDev := ComputeStandardDeviation(values)
	direction := DetectTrendDirection(points)

	return TrendStats{
		Mean:     mean,
		StdDev:   stdDev,
		Min:      minVal,
		Max:      maxVal,
		Direction: direction,
	}, nil
}