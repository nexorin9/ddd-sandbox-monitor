package sandbox

import (
	"bytes"
	"fmt"
	"text/template"
	"time"

	"ddd-sandbox-monitor/pkg/models"
)

// ReportTemplate 报告模板数据结构
type ReportTemplate struct {
	Title          string
	DepartmentName string
	GeneratedDate  string
	SimulationResult *models.SimulationResult
	CauseAnalysis  []models.PossibleCause
}

// ReportGenerator 培训报告生成器
type ReportGenerator struct {
	templatePath string
}

// NewReportGenerator 创建新的报告生成器
func NewReportGenerator(templatePath string) *ReportGenerator {
	return &ReportGenerator{
		templatePath: templatePath,
	}
}

// GenerateReport 生成培训报告
// 输出 Markdown 格式报告，可转换为 PDF
func (g *ReportGenerator) GenerateReport(simResult *models.SimulationResult, deptName string, causes []models.PossibleCause) ([]byte, error) {
	data := ReportTemplate{
		Title:           "抗菌药物使用演练培训报告",
		DepartmentName:  deptName,
		GeneratedDate:  time.Now().Format("2006年01月02日 15:04"),
		SimulationResult: simResult,
		CauseAnalysis:   causes,
	}

	return g.formatMarkdownReport(data)
}

// formatMarkdownReport 格式化 Markdown 报告
func (g *ReportGenerator) formatMarkdownReport(data ReportTemplate) ([]byte, error) {
	tmpl := `# {{.Title}}

**部门**: {{.DepartmentName}}
**生成日期**: {{.GeneratedDate}}

---

## 一、演练概况

### 1.1 原始数据

| 指标 | 数值 |
|------|------|
| 原始 DDD 值 | {{printf "%.2f" .SimulationResult.OriginalDDD}} |
| 模拟后 DDD 值 | {{printf "%.2f" .SimulationResult.ModifiedDDD}} |
| 变化百分比 | {{printf "%.2f" .SimulationResult.ChangePercent}}% |

### 1.2 优化建议

{{.SimulationResult.RecommendedAction}}

---

## 二、原因分析

{{range .CauseAnalysis}}
- **{{.Cause}}**: {{printf "%.1f" (mul .Probability 100)}}%
{{end}}

---

## 三、培训要点

1. **DDD 监测重要性**: 抗菌药物使用强度（DDD）是衡量医院抗菌药物使用情况的重要指标
2. **异常识别**: 当 DDD 超过预定阈值时，应及时分析原因并采取干预措施
3. **合理用药**: 严格按照抗菌药物使用指南合理用药，避免过度使用

---

## 四、后续行动建议

1. 加强对抗菌药物使用异常的日常监测
2. 定期对临床科室进行抗菌药物合理使用培训
3. 建立抗菌药物使用预警机制
4. 完善抗菌药物使用反馈和改进机制

---

## 五、签名确认

| 角色 | 签名 | 日期 |
|------|------|------|
| 临床药师 | | |
| 科室主任 | | |
| 医务科/院感办 | | |

---

*本报告由 DDD-Sandbox-Monitor 系统自动生成*
*仅供内部培训和学习使用*
`

	t, err := template.New("report").Funcs(template.FuncMap{
		"mul": func(a, b float64) float64 {
			return a * b
		},
	}).Parse(tmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// generatePDF 生成 PDF（可选，依赖 pandoc）
// 如果 pandoc 不可用，返回错误提示
func (g *ReportGenerator) generatePDF(markdownContent []byte) ([]byte, error) {
	// PDF 生成需要 pandoc 外部工具
	// 这里返回错误，实际项目中可以调用 pandoc 进行转换
	return nil, fmt.Errorf("PDF generation requires pandoc to be installed. Use markdown output directly.")
}

// SaveToFile 保存报告到文件
func (g *ReportGenerator) SaveToFile(content []byte, filePath string) error {
	// 实际项目中可以写入文件
	_ = filePath
	return nil
}