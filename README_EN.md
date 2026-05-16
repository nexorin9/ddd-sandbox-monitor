# DDD Sandbox Monitor

Antibiotic DDD (Defined Daily Dose) Trend Monitoring and Drill Sandbox System.

## Project Background

DDD (Defined Daily Dose) is a drug consumption statistics unit recommended by WHO, used to evaluate antibiotic use intensity. This system helps pharmacy departments and medical affairs offices monitor department DDD trends, infer possible causes during anomalies, and simulate optimization effects through a drill sandbox to generate training reports.

## Core Features

1. **DDD Calculation Engine**: Calculates DDD values by department/drug dimension based on ATC/DDD standard mappings
2. **Trend Monitoring and Alerts**: Time series data modeling, moving average + standard deviation threshold detection, with tiered anomaly alerts
3. **Cause Inference Engine**: Rule knowledge base + weighted inference, outputs cause probability ranking (surgical infection, data entry errors, etc.)
4. **Drill Sandbox Simulation**: Hypothesis restoration + optimization calculation, simulates DDD changes after "reducing a certain drug by X%"
5. **Training Report Generation**: Export drill results as Markdown/PDF for department training

## Tech Stack

- **Backend**: Go (Gin framework)
- **Frontend**: Vue3 + Vite
- **Database**: SQLite (MVP) / PostgreSQL (Production)

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+
- Git

### Installation

```bash
# Clone the project
git clone <repository>
cd ddd-sandbox-monitor

# Initialize Go modules
go mod tidy

# Install frontend dependencies
cd web
npm install
cd ..

# Configure (copy example config)
cp config/app_config.yaml.example config/app_config.yaml
```

### Running

```bash
# Start backend API server (default port 8080)
go run cmd/server/main.go

# In another terminal, start frontend dev server
cd web
npm run dev
```

### Demo Path

1. After starting the service, access http://localhost:5173 to view the dashboard
2. Import `data/sample_ddd_data.csv` sample data
3. Select "Respiratory Medicine" to view 30-day DDD trend
4. Observe anomaly alert on day 20 (surgical infection caused DDD spike)
5. Enter "Drill Sandbox", select "Imipenem" with 20% reduction
6. View simulation result: DDD dropped from 142 to 68
7. Generate training report PDF

## Directory Structure

```
ddd-sandbox-monitor/
├── cmd/
│   ├── server/          # API server entry point
│   └── cli/             # Command-line client
├── internal/
│   ├── ddd/             # DDD calculation engine
│   ├── engine/          # Cause inference engine
│   ├── sandbox/         # Drill sandbox simulation
│   ├── alert/           # Trend monitoring and alerts
│   ├── api/             # HTTP routing and handlers
│   ├── storage/         # Data persistence
│   └── logging/         # Logging module
├── pkg/models/          # Core data structures
├── config/              # Configuration files
├── migrations/          # Database migration scripts
├── data/                # Sample data
├── templates/           # Report templates
├── web/                 # Vue3 frontend
├── tests/               # Tests
└── README.md
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check |
| POST | /api/v1/ddd/calculate | Calculate DDD |
| GET | /api/v1/ddd/trend/:deptCode | Get trend data |
| GET | /api/v1/alert/:deptCode | Get alert list |
| POST | /api/v1/infer | Infer causes |
| POST | /api/v1/simulate | Drill simulation |
| GET | /api/v1/report/:simulationId | Get report |

## Configuration

Configuration files are located in the `config/` directory:

- `app_config.yaml`: Application-wide configuration
- `api_config.yaml`: API server configuration
- `thresholds.yaml`: Department DDD threshold configuration
- `rules.yaml`: Cause inference rule knowledge base

## Data Format

### Input Data (CSV)

```csv
drug_code,drug_name,atc_code,department,consumption,record_date
D00001,亚胺培南,J01DH51,呼吸内科,1500,2026-04-15
```

### Output Data (JSON)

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

## Testing

```bash
# Run unit tests
go test ./...

# Run integration tests
go test ./tests/integration/...

# Frontend tests
cd web && npm test
```

## License

MIT

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
