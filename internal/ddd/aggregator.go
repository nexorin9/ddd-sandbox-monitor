package ddd

import (
	"ddd-sandbox-monitor/pkg/models"
	"fmt"
	"sort"
	"time"
)

// AggregateResult holds aggregation results for a department
type AggregateResult struct {
	DeptCode    string    `json:"dept_code"`
	Period      string    `json:"period"`
	TotalDDD    float64   `json:"total_ddd"`
	RecordCount int       `json:"record_count"`
}

// Aggregator performs DDD record aggregation by various dimensions
type Aggregator struct {
	calculator *Calculator
}

// NewAggregator creates a new aggregator with a calculator
func NewAggregator(calc *Calculator) *Aggregator {
	return &Aggregator{
		calculator: calc,
	}
}

// AggregateByDepartment aggregates DDD records by department and time granularity
// granularity: "day", "week", or "month"
func (a *Aggregator) AggregateByDepartment(records []models.DDDRecord, granularity string) (map[string][]models.TrendPoint, error) {
	result := make(map[string][]models.TrendPoint)

	// Group records by department
	deptRecords := make(map[string][]models.DDDRecord)
	for _, record := range records {
		deptRecords[record.DeptCode] = append(deptRecords[record.DeptCode], record)
	}

	// Aggregate each department
	for deptCode, deptRecs := range deptRecords {
		trendPoints, err := a.AggregateByPeriod(deptRecs, time.Time{}, time.Time{}, granularity)
		if err != nil {
			return nil, err
		}
		result[deptCode] = trendPoints
	}

	return result, nil
}

// AggregateByPeriod aggregates records within a time window by granularity
func (a *Aggregator) AggregateByPeriod(records []models.DDDRecord, startDate, endDate time.Time, granularity string) ([]models.TrendPoint, error) {
	// If no start/end date provided, use record range
	if startDate.IsZero() {
		for _, r := range records {
			if startDate.IsZero() || r.RecordDate.Before(startDate) {
				startDate = r.RecordDate
			}
			if endDate.IsZero() || r.RecordDate.After(endDate) {
				endDate = r.RecordDate
			}
		}
	}

	// Generate period buckets
	buckets := make(map[string][]models.DDDRecord)
	for _, record := range records {
		bucketKey := getPeriodBucket(record.RecordDate, granularity)
		buckets[bucketKey] = append(buckets[bucketKey], record)
	}

	// Convert buckets to trend points
	trendPoints := make([]models.TrendPoint, 0, len(buckets))
	for period, periodRecords := range buckets {
		var totalDDD float64
		for _, record := range periodRecords {
			// Use pre-calculated DDD value if available, otherwise calculate
			if record.DDDValue > 0 {
				totalDDD += record.DDDValue
			} else {
				// Fallback calculation
				ddd, _ := a.calculator.CalculateSingle(record.DrugCode, record.Consumption)
				totalDDD += ddd
			}
		}

		trendPoints = append(trendPoints, models.TrendPoint{
			Date:      parsePeriodToDate(period, granularity),
			DDDValue:  totalDDD,
			AlertLevel: models.AlertLevelNormal,
		})
	}

	// Sort by date
	sort.Slice(trendPoints, func(i, j int) bool {
		return trendPoints[i].Date.Before(trendPoints[j].Date)
	})

	return trendPoints, nil
}

// GroupByDrug groups records by drug code
func (a *Aggregator) GroupByDrug(records []models.DDDRecord) map[string][]models.DDDRecord {
	result := make(map[string][]models.DDDRecord)
	for _, record := range records {
		result[record.DrugCode] = append(result[record.DrugCode], record)
	}
	return result
}

// GroupByDepartment groups records by department
func (a *Aggregator) GroupByDepartment(records []models.DDDRecord) map[string][]models.DDDRecord {
	result := make(map[string][]models.DDDRecord)
	for _, record := range records {
		result[record.DeptCode] = append(result[record.DeptCode], record)
	}
	return result
}

// getPeriodBucket returns a string key for the period bucket
func getPeriodBucket(t time.Time, granularity string) string {
	year, month, day := t.Date()

	switch granularity {
	case "week":
		year, week := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", year, week)
	case "month":
		return fmt.Sprintf("%d-%02d", year, month)
	case "day":
		return fmt.Sprintf("%d-%02d-%02d", year, month, day)
	default:
		return fmt.Sprintf("%d-%02d-%02d", year, month, day)
	}
}

// parsePeriodToDate converts a period bucket string back to time.Time
func parsePeriodToDate(period string, granularity string) time.Time {
	var t time.Time

	switch granularity {
	case "week":
		// Format: YYYY-Www (e.g., 2024-W01)
		var year, week int
		fmt.Sscanf(period, "%d-W%d", &year, &week)
		// Get first day of that week (Monday)
		t = firstDayOfISOWeek(year, week)
	case "month":
		// Format: YYYY-MM
		var year, month int
		fmt.Sscanf(period, "%d-%d", &year, &month)
		t = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	case "day":
		// Format: YYYY-MM-DD
		var year, month, day int
		fmt.Sscanf(period, "%d-%d-%d", &year, &month, &day)
		t = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	}

	// Convert to local time
	return t.In(time.Local)
}

// firstDayOfISOWeek returns the Monday of the given ISO week
func firstDayOfISOWeek(year, week int) time.Time {
	// Find Jan 4 of that year (always in week 1)
	t := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	// Calculate offset to Monday of that week (Monday = 1, ..., Sunday = 7)
	isoWeekday := int(t.Weekday())
	if isoWeekday == 0 {
		isoWeekday = 7
	}
	mondayOffset := isoWeekday - 1
	t = t.AddDate(0, 0, -mondayOffset)
	// Add weeks to reach the target week
	t = t.AddDate(0, 0, (week-1)*7)
	return t
}