# {{.Title}}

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