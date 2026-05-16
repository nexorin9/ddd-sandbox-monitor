package ddd

import (
	"ddd-sandbox-monitor/pkg/models"
	"sort"
	"testing"
	"time"
)

func TestAggregator_AggregateByDepartment(t *testing.T) {
	// Setup
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	// Create test records
	baseDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 4.0, RecordDate: baseDate},
		{DrugCode: "MEM", DeptCode: "DEPT001", Consumption: 4.0, RecordDate: baseDate},
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 4.0, RecordDate: baseDate.AddDate(0, 0, 1)},
		{DrugCode: "MEM", DeptCode: "DEPT002", Consumption: 2.0, RecordDate: baseDate},
	}

	// Test day granularity
	result, err := agg.AggregateByDepartment(records, "day")
	if err != nil {
		t.Fatalf("AggregateByDepartment failed: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 departments, got %d", len(result))
	}

	// Check DEPT001 has 2 days of data
	if dept001Days := len(result["DEPT001"]); dept001Days != 2 {
		t.Errorf("Expected DEPT001 to have 2 days, got %d", dept001Days)
	}

	// Check DEPT002 has 1 day of data
	if dept002Days := len(result["DEPT002"]); dept002Days != 1 {
		t.Errorf("Expected DEPT002 to have 1 day, got %d", dept002Days)
	}
}

func TestAggregator_AggregateByPeriod(t *testing.T) {
	// Setup
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	// Create test records for a week
	baseDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // Monday
	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate},
		{DrugCode: "MEM", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 0, 1)}, // Tuesday
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 0, 2)}, // Wednesday
	}

	// Test day granularity
	result, err := agg.AggregateByPeriod(records, time.Time{}, time.Time{}, "day")
	if err != nil {
		t.Fatalf("AggregateByPeriod failed: %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 days, got %d", len(result))
	}

	// Check sorted by date
	for i := 1; i < len(result); i++ {
		if result[i].Date.Before(result[i-1].Date) {
			t.Error("Trend points are not sorted by date")
		}
	}
}

func TestAggregator_GroupByDrug(t *testing.T) {
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0},
		{DrugCode: "MEM", DeptCode: "DEPT001", Consumption: 2.0},
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0},
	}

	result := agg.GroupByDrug(records)

	if len(result) != 2 {
		t.Errorf("Expected 2 drugs, got %d", len(result))
	}

	if len(result["IMP"]) != 2 {
		t.Errorf("Expected IMP to have 2 records, got %d", len(result["IMP"]))
	}

	if len(result["MEM"]) != 1 {
		t.Errorf("Expected MEM to have 1 record, got %d", len(result["MEM"]))
	}
}

func TestAggregator_GroupByDepartment(t *testing.T) {
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0},
		{DrugCode: "MEM", DeptCode: "DEPT002", Consumption: 2.0},
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0},
	}

	result := agg.GroupByDepartment(records)

	if len(result) != 2 {
		t.Errorf("Expected 2 departments, got %d", len(result))
	}

	if len(result["DEPT001"]) != 2 {
		t.Errorf("Expected DEPT001 to have 2 records, got %d", len(result["DEPT001"]))
	}

	if len(result["DEPT002"]) != 1 {
		t.Errorf("Expected DEPT002 to have 1 record, got %d", len(result["DEPT002"]))
	}
}

func TestGetPeriodBucket(t *testing.T) {
	testCases := []struct {
		date        time.Time
		granularity string
		expected    string
	}{
		{time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), "day", "2024-01-15"},
		{time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), "month", "2024-01"},
		{time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), "week", "2024-W03"},
	}

	for _, tc := range testCases {
		result := getPeriodBucket(tc.date, tc.granularity)
		if result != tc.expected {
			t.Errorf("getPeriodBucket(%v, %s) = %s; want %s", tc.date, tc.granularity, result, tc.expected)
		}
	}
}

func TestFirstDayOfISOWeek(t *testing.T) {
	// 2024-W01 should start on Monday 2024-01-01
	result := firstDayOfISOWeek(2024, 1)
	expected := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if !result.Equal(expected) {
		t.Errorf("firstDayOfISOWeek(2024, 1) = %v; want %v", result, expected)
	}

	// 2024-W03 should be Monday of week 3
	result = firstDayOfISOWeek(2024, 3)
	expected = time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	if !result.Equal(expected) {
		t.Errorf("firstDayOfISOWeek(2024, 3) = %v; want %v", result, expected)
	}
}

func TestAggregator_MonthGranularity(t *testing.T) {
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	baseDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate},
		{DrugCode: "MEM", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 1, 0)}, // Feb
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 2, 0)}, // Mar
	}

	result, err := agg.AggregateByPeriod(records, time.Time{}, time.Time{}, "month")
	if err != nil {
		t.Fatalf("AggregateByPeriod failed: %v", err)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 months, got %d", len(result))
	}

	// Sort by date
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date.Before(result[j].Date)
	})

	// Check DDD values (IMP DDD = 2g, so 2g consumption = 1 DDD per record)
	// MEM DDD = 2g, so 2g consumption = 1 DDD
	if result[0].DDDValue != 1.0 {
		t.Errorf("Expected January DDD = 1.0, got %f", result[0].DDDValue)
	}
	if result[1].DDDValue != 1.0 {
		t.Errorf("Expected February DDD = 1.0, got %f", result[1].DDDValue)
	}
	if result[2].DDDValue != 1.0 {
		t.Errorf("Expected March DDD = 1.0, got %f", result[2].DDDValue)
	}
}

func TestAggregator_WeekGranularity(t *testing.T) {
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	// Create records spanning 2 weeks
	baseDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // Monday of W01
	records := []models.DDDRecord{
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate},                       // W01
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 0, 1)},     // W01
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 0, 8)},     // W02
		{DrugCode: "IMP", DeptCode: "DEPT001", Consumption: 2.0, RecordDate: baseDate.AddDate(0, 0, 9)},     // W02
	}

	result, err := agg.AggregateByPeriod(records, time.Time{}, time.Time{}, "week")
	if err != nil {
		t.Fatalf("AggregateByPeriod failed: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 weeks, got %d", len(result))
	}

	// Sort by date
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date.Before(result[j].Date)
	})

	// Each week should have 2 DDD (2 records * 2g consumption / 2g DDD = 2 DDD)
	if result[0].DDDValue != 2.0 {
		t.Errorf("Expected W01 DDD = 2.0, got %f", result[0].DDDValue)
	}
	if result[1].DDDValue != 2.0 {
		t.Errorf("Expected W02 DDD = 2.0, got %f", result[1].DDDValue)
	}
}

func TestAggregator_EmptyRecords(t *testing.T) {
	atcMapper := NewATCCodeToDDD()
	atcMapper.LoadFromEmbeddedData()
	calc := NewCalculator(atcMapper)
	agg := NewAggregator(calc)

	result, err := agg.AggregateByDepartment([]models.DDDRecord{}, "day")
	if err != nil {
		t.Fatalf("AggregateByDepartment with empty records failed: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected 0 departments for empty records, got %d", len(result))
	}
}