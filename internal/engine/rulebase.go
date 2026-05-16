package engine

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// CauseType represents the type of potential cause for DDD anomalies
type CauseType string

const (
	CauseSurgicalInfection   CauseType = "手术感染"
	CauseDataEntryError      CauseType = "数据误填"
	CauseNewDrugStart        CauseType = "新药启用"
	CauseDoctorChange        CauseType = "医生变更"
	CauseSeasonalFactor      CauseType = "季节性因素"
	CauseOutbreakEvent       CauseType = "爆发事件"
	CauseProtocolChange      CauseType = "用药方案变更"
	CauseInventoryError      CauseType = "库存数据错误"
	CauseEquipmentMalfunction CauseType = "设备故障"
	CausePatientMixChange    CauseType = "患者结构变化"
	CauseRegionalOutbreak    CauseType = "区域性爆发"
	CauseGuidelineUpdate     CauseType = "指南更新"
)

// Rule represents a cause inference rule
type Rule struct {
	CauseType   CauseType               `yaml:"cause_type"`
	Keywords    []string                `yaml:"keywords"`
	BaseWeight  float64                 `yaml:"base_weight"`
	Conditions  map[string]interface{}  `yaml:"conditions"`
	Department  string                   `yaml:"department,omitempty"`
	TimePattern string                   `yaml:"time_pattern,omitempty"`
}

// ScoredCause represents a cause with its calculated probability score
type ScoredCause struct {
	CauseType   CauseType `json:"cause_type"`
	Probability float64   `json:"probability"`
	MatchedBy   string    `json:"matched_by"`
	Weight      float64   `json:"weight"`
}

// RuleKnowledgeBase stores and manages inference rules
type RuleKnowledgeBase struct {
	rules []Rule
}

// NewRuleKnowledgeBase creates a new empty rule knowledge base
func NewRuleKnowledgeBase() *RuleKnowledgeBase {
	return &RuleKnowledgeBase{
		rules: make([]Rule, 0),
	}
}

// AddRule adds a new rule to the knowledge base
func (kb *RuleKnowledgeBase) AddRule(rule Rule) {
	kb.rules = append(kb.rules, rule)
}

// GetRules returns all rules in the knowledge base
func (kb *RuleKnowledgeBase) GetRules() []Rule {
	return kb.rules
}

// LoadFromYAML loads rules from a YAML file
func (kb *RuleKnowledgeBase) LoadFromYAML(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read YAML file: %w", err)
	}

	var rules []Rule
	if err := yaml.Unmarshal(data, &rules); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	kb.rules = append(kb.rules, rules...)
	return nil
}

// MatchRules finds matching rules based on the given context
func (kb *RuleKnowledgeBase) MatchRules(context map[string]interface{}) []ScoredCause {
	scoredCauses := make([]ScoredCause, 0)

	for _, rule := range kb.rules {
		if score := kb.matchRule(rule, context); score > 0 {
			cause := ScoredCause{
				CauseType:   rule.CauseType,
				Probability: score,
				MatchedBy:   kb.findMatchedKeyword(rule, context),
				Weight:      rule.BaseWeight,
			}
			scoredCauses = append(scoredCauses, cause)
		}
	}

	return scoredCauses
}

// matchRule checks if a rule matches the given context and returns the score
func (kb *RuleKnowledgeBase) matchRule(rule Rule, context map[string]interface{}) float64 {
	// Check department filter
	if dept, ok := context["department"].(string); ok && rule.Department != "" {
		if dept != rule.Department && !kb.matchDepartmentPattern(dept, rule.Department) {
			return 0
		}
	}

	// Check time pattern
	if pattern, ok := context["time_pattern"].(string); ok && rule.TimePattern != "" {
		if !kb.matchTimePattern(pattern, rule.TimePattern) {
			return 0
		}
	}

	// Check keyword matches in context
	matchedKeywords := 0
	for _, keyword := range rule.Keywords {
		if kb.keywordMatchesContext(keyword, context) {
			matchedKeywords++
		}
	}

	if matchedKeywords == 0 {
		return 0
	}

	// Calculate score based on matched keywords and base weight
	matchRatio := float64(matchedKeywords) / float64(len(rule.Keywords))
	baseScore := rule.BaseWeight

	// Apply context modifiers
	modifier := kb.computeContextModifier(context)

	return baseScore * matchRatio * modifier
}

// matchDepartmentPattern checks if department matches the pattern
func (kb *RuleKnowledgeBase) matchDepartmentPattern(dept, pattern string) bool {
	// Support wildcard patterns like "内科" matching "呼吸内科"
	return strings.Contains(dept, pattern) || pattern == "*"
}

// matchTimePattern checks if the time pattern matches
func (kb *RuleKnowledgeBase) matchTimePattern(actual, pattern string) bool {
	// Support patterns like "weekend", "month_start", "flu_season"
	switch pattern {
	case "weekend":
		// Actual should contain day-of-week info
		return strings.Contains(actual, "六") || strings.Contains(actual, "日") ||
			strings.Contains(actual, "Sat") || strings.Contains(actual, "Sun")
	case "flu_season":
		return strings.Contains(actual, "流感") || strings.Contains(actual, "winter")
	default:
		return strings.Contains(actual, pattern)
	}
}

// keywordMatchesContext checks if a keyword matches the context
func (kb *RuleKnowledgeBase) keywordMatchesContext(keyword string, context map[string]interface{}) bool {
	keywordLower := strings.ToLower(keyword)

	// Check in event description
	if event, ok := context["event"].(string); ok {
		if strings.Contains(strings.ToLower(event), keywordLower) {
			return true
		}
	}

	// Check in alert message
	if msg, ok := context["alert_message"].(string); ok {
		if strings.Contains(strings.ToLower(msg), keywordLower) {
			return true
		}
	}

	// Check in keywords list
	if keywords, ok := context["keywords"].([]string); ok {
		for _, k := range keywords {
			if strings.Contains(strings.ToLower(k), keywordLower) {
				return true
			}
		}
	}

	// Check in department
	if dept, ok := context["department"].(string); ok {
		if strings.Contains(strings.ToLower(dept), keywordLower) {
			return true
		}
	}

	// Check in drug name
	if drug, ok := context["drug_name"].(string); ok {
		if strings.Contains(strings.ToLower(drug), keywordLower) {
			return true
		}
	}

	return false
}

// computeContextModifier calculates the context-based score modifier
func (kb *RuleKnowledgeBase) computeContextModifier(context map[string]interface{}) float64 {
	modifier := 1.0

	// Increase score if surgical schedule exists
	if _, ok := context["surgical_schedule"]; ok {
		modifier *= 1.2
	}

	// Increase score if infection report exists
	if _, ok := context["infection_report"]; ok {
		modifier *= 1.3
	}

	// Increase score if recent doctor change
	if change, ok := context["doctor_change"].(bool); ok && change {
		modifier *= 1.15
	}

	// Adjust based on alert level
	if level, ok := context["alert_level"].(string); ok {
		switch level {
		case "severe":
			modifier *= 1.2
		case "warning":
			modifier *= 1.1
		}
	}

	return modifier
}

// findMatchedKeyword finds which keyword matched in the context
func (kb *RuleKnowledgeBase) findMatchedKeyword(rule Rule, context map[string]interface{}) string {
	for _, keyword := range rule.Keywords {
		if kb.keywordMatchesContext(keyword, context) {
			return keyword
		}
	}
	return ""
}

// LoadDefaultRules loads the default set of rules
func (kb *RuleKnowledgeBase) LoadDefaultRules() {
	defaultRules := []Rule{
		{
			CauseType:  CauseSurgicalInfection,
			Keywords:   []string{"手术", "感染", "切口", "术后", "外科"},
			BaseWeight: 0.7,
			Conditions: map[string]interface{}{
				"trend": "up",
			},
		},
		{
			CauseType:  CauseDataEntryError,
			Keywords:   []string{"误填", "录入错误", "数据错误", "单位错误", "数量错误"},
			BaseWeight: 0.5,
			Conditions: map[string]interface{}{
				"pattern": "sudden_change",
			},
		},
		{
			CauseType:  CauseNewDrugStart,
			Keywords:   []string{"新药", "新增", "启用", "首次", "新处方"},
			BaseWeight: 0.6,
			Conditions: map[string]interface{}{
				"pattern": "gradual_increase",
			},
		},
		{
			CauseType:  CauseDoctorChange,
			Keywords:   []string{"换医生", "医生变更", "新医生", "轮转", "交接"},
			BaseWeight: 0.55,
			Conditions: map[string]interface{}{
				"pattern": "sudden_change",
			},
		},
		{
			CauseType:  CauseSeasonalFactor,
			Keywords:   []string{"季节", "流感", "冬季", "夏季", "流感季", "疫情"},
			BaseWeight: 0.65,
			Conditions: map[string]interface{}{
				"season": "winter",
			},
		},
		{
			CauseType:  CauseOutbreakEvent,
			Keywords:   []string{"爆发", "聚集", "群体", "院内感染", "爆发事件"},
			BaseWeight: 0.8,
			Conditions: map[string]interface{}{
				"trend": "sharp_increase",
			},
		},
		{
			CauseType:  CauseProtocolChange,
			Keywords:   []string{"方案变更", "指南更新", "医嘱变更", "用药调整", "新protocol"},
			BaseWeight: 0.6,
			Conditions: map[string]interface{}{
				"pattern": "step_change",
			},
		},
		{
			CauseType:  CauseInventoryError,
			Keywords:   []string{"库存", "盘点", "进货", "退货", "报废"},
			BaseWeight: 0.45,
			Conditions: map[string]interface{}{
				"pattern": "fluctuation",
			},
		},
		{
			CauseType:  CauseEquipmentMalfunction,
			Keywords:   []string{"设备", "故障", "维修", "系统错误", "仪器"},
			BaseWeight: 0.4,
			Conditions: map[string]interface{}{
				"pattern": "data_gap",
			},
		},
		{
			CauseType:  CausePatientMixChange,
			Keywords:   []string{"患者结构", "病情复杂", "重症", "轻症", "转科"},
			BaseWeight: 0.55,
			Conditions: map[string]interface{}{
				"trend": "gradual_increase",
			},
		},
		{
			CauseType:  CauseRegionalOutbreak,
			Keywords:   []string{"区域", "全市", "全省", "跨院", "聚集性"},
			BaseWeight: 0.75,
			Conditions: map[string]interface{}{
				"trend": "sharp_increase",
			},
		},
		{
			CauseType:  CauseGuidelineUpdate,
			Keywords:   []string{"指南", "专家共识", "新规范", "政策", "更新"},
			BaseWeight: 0.5,
			Conditions: map[string]interface{}{
				"pattern": "gradual_increase",
			},
		},
	}

	for _, rule := range defaultRules {
		kb.AddRule(rule)
	}
}

// ValidateRule validates a rule structure
func (kb *RuleKnowledgeBase) ValidateRule(rule Rule) error {
	if rule.CauseType == "" {
		return fmt.Errorf("rule must have a CauseType")
	}
	if rule.BaseWeight < 0 || rule.BaseWeight > 1 {
		return fmt.Errorf("BaseWeight must be between 0 and 1")
	}
	if len(rule.Keywords) == 0 {
		return fmt.Errorf("rule must have at least one keyword")
	}
	return nil
}

// GetRuleByCauseType returns rules matching a specific cause type
func (kb *RuleKnowledgeBase) GetRuleByCauseType(causeType CauseType) []Rule {
	rules := make([]Rule, 0)
	for _, rule := range kb.rules {
		if rule.CauseType == causeType {
			rules = append(rules, rule)
		}
	}
	return rules
}

// MatchWithRegex applies regex matching for context values
func (kb *RuleKnowledgeBase) MatchWithRegex(pattern string, text string) bool {
	matched, _ := regexp.MatchString(pattern, text)
	return matched
}