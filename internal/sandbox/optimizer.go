package sandbox

import (
	"errors"
	"fmt"
	"sort"

	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/pkg/models"
)

// Optimizer optimizes drug consumption to achieve target DDD
type Optimizer struct {
	calc            *ddd.Calculator
	atcMapper       *ddd.ATCCodeToDDD
	baselineByDept  map[string][]models.DDDRecord
}

// OptimizationAction represents a recommended action to optimize DDD
type OptimizationAction struct {
	DrugCode               string  `json:"drug_code"`
	DrugName               string  `json:"drug_name"`
	CurrentConsumption     float64 `json:"current_consumption"`
	RecommendedReduction   float64 `json:"recommended_reduction_percent"`
	TargetConsumption      float64 `json:"target_consumption"`
	CurrentDDDContribution float64 `json:"current_ddd_contribution"`
	TargetDDDContribution  float64 `json:"target_ddd_contribution"`
}

// NewOptimizer creates a new optimizer
func NewOptimizer(calc *ddd.Calculator, atcMapper *ddd.ATCCodeToDDD) *Optimizer {
	return &Optimizer{
		calc:           calc,
		atcMapper:      atcMapper,
		baselineByDept: make(map[string][]models.DDDRecord),
	}
}

// SetBaseline sets the historical baseline for a department
func (o *Optimizer) SetBaseline(deptCode string, records []models.DDDRecord) {
	o.baselineByDept[deptCode] = records
}

// Optimize calculates the optimal reduction actions to achieve target DDD
func (o *Optimizer) Optimize(deptCode string, targetDDD float64) ([]OptimizationAction, error) {
	if targetDDD <= 0 {
		return nil, errors.New("target DDD must be positive")
	}

	// Get baseline records for department
	records, ok := o.baselineByDept[deptCode]
	if !ok || len(records) == 0 {
		return nil, fmt.Errorf("no baseline data for department %s", deptCode)
	}

	// Calculate current DDD for department
	currentDDD := o.calc.CalculateDepartment(records)

	if currentDDD <= targetDDD {
		// Already at or below target, no action needed
		return []OptimizationAction{}, nil
	}

	gap := currentDDD - targetDDD
	return o.findOptimalReduction(deptCode, gap, records, currentDDD)
}

// computeGap calculates the gap between current and target DDD
func (o *Optimizer) computeGap(currentDDD float64, targetDDD float64) float64 {
	gap := currentDDD - targetDDD
	if gap < 0 {
		return 0
	}
	return gap
}

// findOptimalReduction finds the optimal reduction actions to close the gap
func (o *Optimizer) findOptimalReduction(deptCode string, gap float64, records []models.DDDRecord, currentDDD float64) ([]OptimizationAction, error) {
	// Group records by drug
	drugGroups := make(map[string][]models.DDDRecord)
	for _, r := range records {
		drugGroups[r.DrugCode] = append(drugGroups[r.DrugCode], r)
	}

	// Calculate DDD contribution for each drug
	type drugContribution struct {
		drugCode   string
		dddValue  float64
		totalCons float64
	}
	var contributions []drugContribution
	for drugCode, drugRecords := range drugGroups {
		dddVal := o.calc.CalculateDepartment(drugRecords)
		var totalCons float64
		for _, r := range drugRecords {
			totalCons += r.Consumption
		}
		contributions = append(contributions, drugContribution{
			drugCode:   drugCode,
			dddValue:  dddVal,
			totalCons: totalCons,
		})
	}

	// Sort by DDD contribution (descending) - prioritize drugs with highest DDD contribution
	sort.Slice(contributions, func(i, j int) bool {
		return contributions[i].dddValue > contributions[j].dddValue
	})

	var actions []OptimizationAction
	remainingGap := gap

	for _, contrib := range contributions {
		if remainingGap <= 0 {
			break
		}

		// Skip drugs with zero contribution
		if contrib.dddValue <= 0 {
			continue
		}

		// Calculate what percentage of this drug's DDD contribution would close the gap
		contribRatio := contrib.dddValue / currentDDD
		shareOfGap := gap * contribRatio

		// Calculate reduction needed for this drug
		// reduction = shareOfGap / (contrib.dddValue / contrib.totalCons) = shareOfGap * contrib.totalCons / contrib.dddValue
		// But we want percentage, so: reductionPercent = shareOfGap / contrib.dddValue * 100
		reducePercent := (shareOfGap / contrib.dddValue) * 100

		// Cap at 100%
		if reducePercent > 100 {
			reducePercent = 100
		}

		// Calculate actual reduction amount
		reduceAmount := contrib.totalCons * (reducePercent / 100)
		targetCons := contrib.totalCons - reduceAmount

		// Get drug name from ATC mapper if available
		drugName := contrib.drugCode
		if name, found := o.atcMapper.GetDrugName(contrib.drugCode); found {
			drugName = name
		}

		action := OptimizationAction{
			DrugCode:               contrib.drugCode,
			DrugName:               drugName,
			CurrentConsumption:     contrib.totalCons,
			RecommendedReduction:   reducePercent,
			TargetConsumption:      targetCons,
			CurrentDDDContribution: contrib.dddValue,
			TargetDDDContribution:  contrib.dddValue * (1 - reducePercent/100),
		}
		actions = append(actions, action)

		remainingGap -= contrib.dddValue * (reducePercent / 100)
	}

	// Prioritize actions (already sorted by contribution)
	return o.prioritizeActions(actions), nil
}

// prioritizeActions sorts actions by DDD contribution reduction (highest first)
func (o *Optimizer) prioritizeActions(actions []OptimizationAction) []OptimizationAction {
	sort.Slice(actions, func(i, j int) bool {
		return actions[i].CurrentDDDContribution > actions[j].CurrentDDDContribution
	})
	return actions
}