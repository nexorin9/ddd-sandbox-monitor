package ddd

import (
	"errors"
	"fmt"

	"ddd-sandbox-monitor/pkg/models"
)

// DDDRecordWithValue extends DDDRecord with calculated DDD value
type DDDRecordWithValue struct {
	models.DDDRecord
	DDDValue    float64
	DDDUnit     string
	ConsumptionUnit string
}

// Calculator performs DDD calculations
type Calculator struct {
	atcMapper *ATCCodeToDDD
}

// NewCalculator creates a new DDD calculator with ATC mapper
func NewCalculator(atcMapper *ATCCodeToDDD) *Calculator {
	return &Calculator{
		atcMapper: atcMapper,
	}
}

// CalculateSingle calculates DDD for a single drug consumption
// DDD = Consumption / DDDValue (in DDD units)
func (c *Calculator) CalculateSingle(drugCode string, consumption float64) (float64, error) {
	if consumption < 0 {
		return 0, errors.New("consumption cannot be negative")
	}

	dddValue, found := c.atcMapper.Lookup(drugCode)
	if !found {
		return 0, fmt.Errorf("drug code %s not found in ATC mapping", drugCode)
	}

	if dddValue <= 0 {
		return 0, fmt.Errorf("invalid DDD value for drug code %s", drugCode)
	}

	ddd := consumption / dddValue
	return ddd, nil
}

// CalculateByRecords calculates DDD values for a slice of DDD records
func (c *Calculator) CalculateByRecords(records []models.DDDRecord) ([]DDDRecordWithValue, error) {
	results := make([]DDDRecordWithValue, 0, len(records))

	for _, record := range records {
		dddValue, found := c.atcMapper.Lookup(record.DrugCode)
		if !found {
			// Skip records with unknown drug codes but continue processing
			continue
		}

		ddd := record.Consumption / dddValue

		results = append(results, DDDRecordWithValue{
			DDDRecord:      record,
			DDDValue:       ddd,
			DDDUnit:        c.atcMapper.GetDDDUnit(record.DrugCode),
			ConsumptionUnit: "g", // default assumption, actual implementation would check
		})
	}

	return results, nil
}

// CalculateDepartment calculates total DDD for a department by summing all records
func (c *Calculator) CalculateDepartment(records []models.DDDRecord) float64 {
	var totalDDD float64

	for _, record := range records {
		dddValue, found := c.atcMapper.Lookup(record.DrugCode)
		if !found {
			continue
		}

		if dddValue > 0 {
			totalDDD += record.Consumption / dddValue
		}
	}

	return totalDDD
}

// CalculateAllDepartments calculates total DDD for all departments
func (c *Calculator) CalculateAllDepartments(recordsByDept map[string][]models.DDDRecord) map[string]float64 {
	result := make(map[string]float64)

	for deptCode, records := range recordsByDept {
		result[deptCode] = c.CalculateDepartment(records)
	}

	return result
}

// CalculateWithUnitConversion calculates DDD with unit conversion
// Supported units: g (grams), mg (milligrams), ml (milliliters)
// Returns DDD value and any error
func (c *Calculator) CalculateWithUnitConversion(drugCode string, consumption float64, unit string) (float64, error) {
	// Convert to base unit (grams for solid, ml for liquid)
	convertedConsumption := convertToBaseUnit(consumption, unit)

	return c.CalculateSingle(drugCode, convertedConsumption)
}

// convertToBaseUnit converts consumption to base unit (grams for solids, ml for liquids)
func convertToBaseUnit(consumption float64, unit string) float64 {
	switch unit {
	case "mg":
		return consumption / 1000.0 // mg to g
	case "g":
		return consumption // already in grams
	case "ml":
		return consumption // ml stays as ml for liquid calculations
	case "L", "l":
		return consumption * 1000.0 // liters to ml
	default:
		return consumption // assume base unit
	}
}