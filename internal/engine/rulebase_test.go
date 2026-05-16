package engine

import (
	"testing"
)

func TestNewRuleKnowledgeBase(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	if kb == nil {
		t.Fatal("NewRuleKnowledgeBase should not return nil")
	}
	if len(kb.rules) != 0 {
		t.Errorf("expected empty rules, got %d", len(kb.rules))
	}
}

func TestAddRule(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	rule := Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术", "感染"},
		BaseWeight: 0.7,
	}

	kb.AddRule(rule)

	if len(kb.rules) != 1 {
		t.Errorf("expected 1 rule, got %d", len(kb.rules))
	}

	if kb.rules[0].CauseType != CauseSurgicalInfection {
		t.Errorf("expected CauseType %v, got %v", CauseSurgicalInfection, kb.rules[0].CauseType)
	}
}

func TestGetRules(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	kb.AddRule(Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术", "感染"},
		BaseWeight: 0.7,
	})

	kb.AddRule(Rule{
		CauseType:  CauseDataEntryError,
		Keywords:   []string{"误填", "数据错误"},
		BaseWeight: 0.5,
	})

	rules := kb.GetRules()
	if len(rules) != 2 {
		t.Errorf("expected 2 rules, got %d", len(rules))
	}
}

func TestLoadDefaultRules(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()

	rules := kb.GetRules()
	if len(rules) < 10 {
		t.Errorf("expected at least 10 default rules, got %d", len(rules))
	}

	// Verify a known rule exists
	hasSurgicalInfection := false
	for _, rule := range rules {
		if rule.CauseType == CauseSurgicalInfection {
			hasSurgicalInfection = true
			if rule.BaseWeight != 0.7 {
				t.Errorf("expected BaseWeight 0.7 for surgical infection, got %f", rule.BaseWeight)
			}
			break
		}
	}

	if !hasSurgicalInfection {
		t.Error("expected to find CauseSurgicalInfection rule")
	}
}

func TestMatchRules(t *testing.T) {
	kb := NewRuleKnowledgeBase()
	kb.LoadDefaultRules()

	context := map[string]interface{}{
		"department":   "呼吸内科",
		"event":       "术后感染爆发",
		"alert_level":  "severe",
		"surgical_schedule": true,
	}

	causes := kb.MatchRules(context)
	if len(causes) == 0 {
		t.Error("expected at least one matched cause")
	}
}

func TestMatchRulesWithKeywordMatching(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	kb.AddRule(Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术", "感染"},
		BaseWeight: 0.7,
		Conditions: map[string]interface{}{
			"trend": "up",
		},
	})

	context := map[string]interface{}{
		"event": "患者手术后出现感染",
	}

	causes := kb.MatchRules(context)
	if len(causes) == 0 {
		t.Error("expected at least one matched cause for keyword '手术'")
	}
}

func TestMatchRulesNoMatch(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	kb.AddRule(Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术", "感染"},
		BaseWeight: 0.7,
	})

	context := map[string]interface{}{
		"event": "常规查房无异常",
	}

	causes := kb.MatchRules(context)
	if len(causes) != 0 {
		t.Errorf("expected no matches, got %d", len(causes))
	}
}

func TestValidateRule(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	// Valid rule
	validRule := Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术"},
		BaseWeight: 0.7,
	}

	if err := kb.ValidateRule(validRule); err != nil {
		t.Errorf("expected valid rule, got error: %v", err)
	}

	// Invalid rule - empty cause type
	invalidRule := Rule{
		CauseType:  "",
		Keywords:   []string{"手术"},
		BaseWeight: 0.7,
	}

	if err := kb.ValidateRule(invalidRule); err == nil {
		t.Error("expected error for empty CauseType")
	}

	// Invalid rule - invalid base weight
	invalidWeightRule := Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术"},
		BaseWeight: 1.5,
	}

	if err := kb.ValidateRule(invalidWeightRule); err == nil {
		t.Error("expected error for BaseWeight > 1")
	}

	// Invalid rule - no keywords
	noKeywordRule := Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{},
		BaseWeight: 0.7,
	}

	if err := kb.ValidateRule(noKeywordRule); err == nil {
		t.Error("expected error for empty keywords")
	}
}

func TestGetRuleByCauseType(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	kb.AddRule(Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"手术"},
		BaseWeight: 0.7,
	})

	kb.AddRule(Rule{
		CauseType:  CauseDataEntryError,
		Keywords:   []string{"误填"},
		BaseWeight: 0.5,
	})

	kb.AddRule(Rule{
		CauseType:  CauseSurgicalInfection,
		Keywords:   []string{"术后"},
		BaseWeight: 0.6,
	})

	rules := kb.GetRuleByCauseType(CauseSurgicalInfection)
	if len(rules) != 2 {
		t.Errorf("expected 2 rules for CauseSurgicalInfection, got %d", len(rules))
	}
}

func TestMatchWithRegex(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	if !kb.MatchWithRegex("手术.*感染", "手术后感染") {
		t.Error("expected regex to match")
	}

	if kb.MatchWithRegex("手术.*感染", "常规查房") {
		t.Error("expected regex not to match")
	}
}

func TestMatchDepartmentPattern(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	if !kb.matchDepartmentPattern("呼吸内科", "内科") {
		t.Error("expected '呼吸内科' to match pattern '内科'")
	}

	if kb.matchDepartmentPattern("消化内科", "呼吸") {
		t.Error("expected '消化内科' not to match pattern '呼吸'")
	}

	if !kb.matchDepartmentPattern("内科", "*") {
		t.Error("expected wildcard '*' to match any department")
	}
}

func TestKeywordMatching(t *testing.T) {
	kb := NewRuleKnowledgeBase()

	tests := []struct {
		name     string
		keyword  string
		context  map[string]interface{}
		expected bool
	}{
		{
			name:    "match in event",
			keyword: "手术",
			context: map[string]interface{}{
				"event": "患者进行手术治疗",
			},
			expected: true,
		},
		{
			name:    "no match",
			keyword: "手术",
			context: map[string]interface{}{
				"event": "常规查房",
			},
			expected: false,
		},
		{
			name:    "match in alert_message",
			keyword: "感染",
			context: map[string]interface{}{
				"alert_message": "疑似院内感染",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := kb.keywordMatchesContext(tt.keyword, tt.context)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}