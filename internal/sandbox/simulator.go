package sandbox

import (
	"errors"
	"fmt"

	"ddd-sandbox-monitor/internal/ddd"
	"ddd-sandbox-monitor/pkg/models"
)

// ReductionPlan 减少计划
type ReductionPlan struct {
	DrugCode          string  `json:"drug_code"`
	DrugName          string  `json:"drug_name"`
	CurrentConsumption float64 `json:"current_consumption"`
	ReducePercent     float64 `json:"reduce_percent"`
}

// DrugContribution 药品贡献
type DrugContribution struct {
	DrugCode             string  `json:"drug_code"`
	DrugName             string  `json:"drug_name"`
	OriginalContribution float64 `json:"original_contribution"`
	SimulatedContribution float64 `json:"simulated_contribution"`
}

// Simulator 演练沙盘模拟器
type Simulator struct {
	calculator *ddd.Calculator
	baselines map[string][]models.DDDRecord // 科室历史基线
}

// NewSimulator 创建新的模拟器
func NewSimulator(calc *ddd.Calculator) *Simulator {
	return &Simulator{
		calculator: calc,
		baselines:  make(map[string][]models.DDDRecord),
	}
}

// Simulate 执行演练模拟
// 给定"减少某药品X%"，计算模拟后DDD值
func (s *Simulator) Simulate(deptCode string, reduction ReductionPlan) (*models.SimulationResult, error) {
	if s.calculator == nil {
		return nil, errors.New("calculator is required")
	}

	if deptCode == "" {
		return nil, errors.New("department code is required")
	}

	if reduction.DrugCode == "" {
		return nil, errors.New("drug code is required")
	}

	if reduction.ReducePercent < 0 || reduction.ReducePercent > 100 {
		return nil, errors.New("reduce percent must be between 0 and 100")
	}

	// 还原假设前的历史基线
	baseline, err := s.restoreBaseline(deptCode)
	if err != nil {
		return nil, fmt.Errorf("failed to restore baseline: %w", err)
	}

	if len(baseline) == 0 {
		return nil, errors.New("no baseline data for department")
	}

	// 计算原始 DDD
	originalDDD := s.calculator.CalculateDepartment(baseline)

	// 计算模拟后的 DDD
	simulatedRecords := s.computeSimulatedRecords(baseline, reduction)
	simulatedDDD := s.calculator.CalculateDepartment(simulatedRecords)

	// 计算变化百分比
	changePercent := 0.0
	if originalDDD > 0 {
		changePercent = ((simulatedDDD - originalDDD) / originalDDD) * 100
	}

	// 生成优化建议
	recommendedAction := s.generateRecommendation(reduction, originalDDD, simulatedDDD)

	return &models.SimulationResult{
		OriginalDDD:      originalDDD,
		ModifiedDDD:     simulatedDDD,
		ChangePercent:   changePercent,
		RecommendedAction: recommendedAction,
	}, nil
}

// restoreBaseline 还原假设前的历史基线
func (s *Simulator) restoreBaseline(deptCode string) ([]models.DDDRecord, error) {
	if baseline, ok := s.baselines[deptCode]; ok {
		// 返回副本避免修改原始数据
		result := make([]models.DDDRecord, len(baseline))
		copy(result, baseline)
		return result, nil
	}

	// 如果没有存储的基线，尝试从计算器获取（需要外部数据源）
	return nil, errors.New("baseline not available - call SetBaseline first")
}

// SetBaseline 设置科室历史基线
func (s *Simulator) SetBaseline(deptCode string, records []models.DDDRecord) {
	// 存储副本
	baselineCopy := make([]models.DDDRecord, len(records))
	copy(baselineCopy, records)
	s.baselines[deptCode] = baselineCopy
}

// computeSimulatedRecords 计算模拟后的记录
func (s *Simulator) computeSimulatedRecords(records []models.DDDRecord, reduction ReductionPlan) []models.DDDRecord {
	result := make([]models.DDDRecord, len(records))

	for i, record := range records {
		result[i] = record // 复制原始记录

		if record.DrugCode == reduction.DrugCode {
			// 应用减少百分比
			reducedConsumption := record.Consumption * (1 - reduction.ReducePercent/100)
			result[i].Consumption = reducedConsumption
		}
	}

	return result
}

// computeSimulatedDDD 计算模拟后的 DDD 值
func (s *Simulator) computeSimulatedDDD(records []models.DDDRecord, reduction ReductionPlan) float64 {
	simulatedRecords := s.computeSimulatedRecords(records, reduction)
	return s.calculator.CalculateDepartment(simulatedRecords)
}

// generateBreakdown 生成分解信息
func (s *Simulator) generateBreakdown(records []models.DDDRecord, reduction ReductionPlan) []DrugContribution {
	breakdown := make([]DrugContribution, 0)

	for _, record := range records {
		originalDDD, _ := s.calculator.CalculateSingle(record.DrugCode, record.Consumption)

		var simulatedConsumption float64
		if record.DrugCode == reduction.DrugCode {
			simulatedConsumption = record.Consumption * (1 - reduction.ReducePercent/100)
		} else {
			simulatedConsumption = record.Consumption
		}

		simulatedDDD, _ := s.calculator.CalculateSingle(record.DrugCode, simulatedConsumption)

		breakdown = append(breakdown, DrugContribution{
			DrugCode:             record.DrugCode,
			DrugName:             record.DrugCode, // 实际应用中应查表获取名称
			OriginalContribution: originalDDD,
			SimulatedContribution: simulatedDDD,
		})
	}

	return breakdown
}

// generateRecommendation 生成优化建议
func (s *Simulator) generateRecommendation(reduction ReductionPlan, originalDDD, simulatedDDD float64) string {
	action := fmt.Sprintf("建议减少 %s (%.1f%%)，预计DDD从 %.2f 降至 %.2f",
		reduction.DrugCode, reduction.ReducePercent, originalDDD, simulatedDDD)
	return action
}

// SimulateMultipleDrugs 多药品联合模拟
func (s *Simulator) SimulateMultipleDrugs(deptCode string, reductions []ReductionPlan) (*models.SimulationResult, error) {
	if s.calculator == nil {
		return nil, errors.New("calculator is required")
	}

	if deptCode == "" {
		return nil, errors.New("department code is required")
	}

	if len(reductions) == 0 {
		return nil, errors.New("at least one reduction plan is required")
	}

	// 还原基线
	baseline, err := s.restoreBaseline(deptCode)
	if err != nil {
		return nil, fmt.Errorf("failed to restore baseline: %w", err)
	}

	if len(baseline) == 0 {
		return nil, errors.New("no baseline data for department")
	}

	// 计算原始 DDD
	originalDDD := s.calculator.CalculateDepartment(baseline)

	// 应用所有减少计划
	simulatedRecords := s.computeSimulatedRecordsMultiple(baseline, reductions)
	simulatedDDD := s.calculator.CalculateDepartment(simulatedRecords)

	// 计算变化百分比
	changePercent := 0.0
	if originalDDD > 0 {
		changePercent = ((simulatedDDD - originalDDD) / originalDDD) * 100
	}

	// 生成建议
	actionDesc := "建议减少: "
	for _, r := range reductions {
		actionDesc += fmt.Sprintf("%s(%.1f%%) ", r.DrugCode, r.ReducePercent)
	}

	return &models.SimulationResult{
		OriginalDDD:        originalDDD,
		ModifiedDDD:       simulatedDDD,
		ChangePercent:     changePercent,
		RecommendedAction: actionDesc,
	}, nil
}

// computeSimulatedRecordsMultiple 应用多个减少计划
func (s *Simulator) computeSimulatedRecordsMultiple(records []models.DDDRecord, reductions []ReductionPlan) []models.DDDRecord {
	// 建立 drugCode -> reduction 映射
	reductionMap := make(map[string]float64)
	for _, r := range reductions {
		reductionMap[r.DrugCode] = r.ReducePercent
	}

	result := make([]models.DDDRecord, len(records))
	for i, record := range records {
		result[i] = record
		if reducePercent, ok := reductionMap[record.DrugCode]; ok {
			result[i].Consumption = record.Consumption * (1 - reducePercent/100)
		}
	}

	return result
}