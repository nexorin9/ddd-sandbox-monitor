package alert

import (
	"math"
	"testing"
	"time"
)

func TestComputeMovingAverage(t *testing.T) {
	tests := []struct {
		name    string
		points  []TrendPoint
		window  int
		wantErr bool
	}{
		{
			name: "normal case with window 3",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 20},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 30},
				{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), DDDValue: 40},
				{Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC), DDDValue: 50},
			},
			window:  3,
			wantErr: false,
		},
		{
			name: "window larger than data",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 20},
			},
			window:  5,
			wantErr: false,
		},
		{
			name: "empty points",
			points: []TrendPoint{},
			window:  3,
			wantErr: true,
		},
		{
			name: "zero window",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
			},
			window:  0,
			wantErr: true,
		},
		{
			name: "negative window",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
			},
			window:  -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ComputeMovingAverage(tt.points, tt.window)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if len(result) != len(tt.points) {
				t.Errorf("result length mismatch: got %d, want %d", len(result), len(tt.points))
			}
			// First element should be just the first value (not enough data for full window)
			if len(tt.points) > 0 && len(result) > 0 {
				expectedFirst := tt.points[0].DDDValue
				if result[0] != expectedFirst {
					t.Errorf("first MA value: got %f, want %f", result[0], expectedFirst)
				}
			}
		})
	}
}

func TestComputeStandardDeviation(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   float64
	}{
		{
			name:   "empty slice",
			values: []float64{},
			want:   0,
		},
		{
			name:   "single value",
			values: []float64{5},
			want:   0,
		},
		{
			name:   "two values",
			values: []float64{4, 6},
			want:   1.0,
		},
		{
			name:   "three values",
			values: []float64{2, 4, 4},
			want:   0.94280904158,
		},
		{
			name:   "five values",
			values: []float64{10, 12, 12, 14, 14},
			want:   1.49666296439,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ComputeStandardDeviation(tt.values)
			if math.Abs(result-tt.want) > 0.001 {
				t.Errorf("ComputeStandardDeviation() = %f, want %f", result, tt.want)
			}
		})
	}
}

func TestDetectTrendDirection(t *testing.T) {
	tests := []struct {
		name   string
		points []TrendPoint
		want   TrendDirection
	}{
		{
			name:   "empty points",
			points: []TrendPoint{},
			want:   TrendStable,
		},
		{
			name: "single point",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
			},
			want: TrendStable,
		},
		{
			name: "upward trend",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 20},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 30},
				{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), DDDValue: 40},
			},
			want: TrendUp,
		},
		{
			name: "downward trend",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 40},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 30},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 20},
				{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), DDDValue: 10},
			},
			want: TrendDown,
		},
		{
			name: "stable trend",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 11},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), DDDValue: 10},
			},
			want: TrendStable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectTrendDirection(tt.points)
			if result != tt.want {
				t.Errorf("DetectTrendDirection() = %v, want %v", result, tt.want)
			}
		})
	}
}

func TestComputeZScore(t *testing.T) {
	tests := []struct {
		name   string
		value  float64
		mean   float64
		stdDev float64
		want   float64
	}{
		{
			name:   "normal case",
			value:  15,
			mean:   10,
			stdDev: 5,
			want:   1,
		},
		{
			name:   "zero stdDev",
			value:  15,
			mean:   10,
			stdDev: 0,
			want:   0,
		},
		{
			name:   "negative z-score",
			value:  5,
			mean:   10,
			stdDev: 5,
			want:   -1,
		},
		{
			name:   "value equals mean",
			value:  10,
			mean:   10,
			stdDev: 5,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ComputeZScore(tt.value, tt.mean, tt.stdDev)
			if math.Abs(result-tt.want) > 0.001 {
				t.Errorf("ComputeZScore() = %f, want %f", result, tt.want)
			}
		})
	}
}

func TestComputeTrendStats(t *testing.T) {
	tests := []struct {
		name    string
		points  []TrendPoint
		wantErr bool
	}{
		{
			name: "normal case",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 20},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 30},
			},
			wantErr: false,
		},
		{
			name:    "empty points",
			points:  []TrendPoint{},
			wantErr: true,
		},
		{
			name: "upward trend stats",
			points: []TrendPoint{
				{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DDDValue: 10},
				{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), DDDValue: 20},
				{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), DDDValue: 30},
				{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), DDDValue: 40},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ComputeTrendStats(tt.points)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if result.Mean <= 0 {
				t.Errorf("Mean should be positive")
			}
			if result.Min > result.Max {
				t.Errorf("Min should not be greater than Max")
			}
		})
	}
}

func TestTrendDirectionString(t *testing.T) {
	tests := []struct {
		td    TrendDirection
		want  string
	}{
		{TrendStable, "stable"},
		{TrendUp, "up"},
		{TrendDown, "down"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.td.String(); got != tt.want {
				t.Errorf("TrendDirection.String() = %v, want %v", got, tt.want)
			}
		})
	}
}