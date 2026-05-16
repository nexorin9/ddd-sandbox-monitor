# DDD Sandbox Monitor

抗菌药物 DDD（限定日剂量）趋势监测与演练沙盘系统。

## 项目背景

DDD（Defined Daily Dose，限定日剂量）是 WHO 推荐的药品消耗统计单位，用于评估抗菌药物使用强度。本系统帮助药学部、医务科监控科室 DDD 趋势，异常时推断可能原因，并通过演练沙盘模拟优化效果，生成培训报告。

## 核心功能

1. **DDD 计算引擎**：基于 ATC/DDD 标准映射，计算科室/药品维度的 DDD 值
2. **趋势监测与警报**：时序数据建模，移动平均+标准差阈值检测，异常分级告警
3. **原因推断引擎**：规则知识库+加权推断，输出原因概率排序（手术感染、数据误填等）
4. **演练沙盘模拟**：假设还原+优化计算，模拟「减少某药品X%」后的 DDD 变化
5. **培训报告生成**：演练结果导出为 Markdown/PDF，用于科室内训

## 技术栈

- **后端**：Go（Gin 框架）
- **前端**：Vue3 + Vite
- **数据库**：SQLite（MVP）/ PostgreSQL（生产）

## 快速开始

### 前置依赖

- Go 1.21+
- Node.js 18+
- Git

### 安装

```bash
# 克隆项目
git clone <repository>
cd ddd-sandbox-monitor

# 初始化 Go 模块
go mod tidy

# 安装前端依赖
cd web
npm install
cd ..

# 配置（复制示例配置）
cp config/app_config.yaml.example config/app_config.yaml
```

### 运行

```bash
# 启动后端 API 服务（默认端口 8080）
go run cmd/server/main.go

# 另起终端，启动前端开发服务器
cd web
npm run dev
```

### 演示路径

1. 启动服务后访问 http://localhost:5173 查看大屏
2. 导入 `data/sample_ddd_data.csv` 样例数据
3. 选择「呼吸内科」，查看 30 天 DDD 趋势
4. 观察第 20 天异常警报（手术感染导致 DDD 飙升）
5. 进入「演练沙盘」，选择「亚胺培南」减少 20%
6. 查看模拟结果：DDD 从 142 降至 68
7. 生成培训报告 PDF

## 目录结构

```
ddd-sandbox-monitor/
├── cmd/
│   ├── server/          # API 服务入口
│   └── cli/             # 命令行客户端
├── internal/
│   ├── ddd/             # DDD 计算引擎
│   ├── engine/          # 原因推断引擎
│   ├── sandbox/         # 演练沙盘模拟
│   ├── alert/           # 趋势监测与警报
│   ├── api/             # HTTP 路由与处理器
│   ├── storage/          # 数据持久化
│   └── logging/          # 日志模块
├── pkg/models/          # 核心数据结构
├── config/              # 配置文件
├── migrations/          # 数据库迁移脚本
├── data/                # 样例数据
├── templates/           # 报告模板
├── web/                 # Vue3 前端
├── tests/               # 测试
└── README.md
```

## API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /health | 健康检查 |
| POST | /api/v1/ddd/calculate | 计算 DDD |
| GET | /api/v1/ddd/trend/:deptCode | 获取趋势数据 |
| GET | /api/v1/alert/:deptCode | 获取警报列表 |
| POST | /api/v1/infer | 推断原因 |
| POST | /api/v1/simulate | 演练模拟 |
| GET | /api/v1/report/:simulationId | 获取报告 |

## 配置说明

配置文件位于 `config/` 目录：

- `app_config.yaml`：应用全局配置
- `api_config.yaml`：API 服务器配置
- `thresholds.yaml`：科室 DDD 阈值配置
- `rules.yaml`：原因推断规则知识库

## 数据格式

### 输入数据（CSV）

```csv
drug_code,drug_name,atc_code,department,consumption,record_date
D00001,亚胺培南,J01DH51,呼吸内科,1500,2026-04-15
```

### 输出数据（JSON）

```json
{
  "ddd_value": 75.0,
  "ddd_trend_7d": [68, 72, 70, 74, 78, 82, 75],
  "alert_level": "warning",
  "possible_causes": [
    {"cause": "手术感染", "probability": 0.6},
    {"cause": "数据误填", "probability": 0.25}
  ],
  "simulation_result": {
    "original_ddd": 142,
    "simulated_ddd": 68,
    "change_percent": -52
  }
}
```

## 测试

```bash
# 运行单元测试
go test ./...

# 运行集成测试
go test ./tests/integration/...

# 前端测试
cd web && npm test
```

## License

MIT

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |