import axios from 'axios'

const API_BASE = '/api/v1'

const api = axios.create({
  baseURL: API_BASE,
  timeout: 10000
})

export default {
  // DDD calculations
  calculateDDD(drugCode, consumption) {
    return api.post('/ddd/calculate', { drug_code: drugCode, consumption })
  },

  getTrend(deptCode) {
    return api.get(`/ddd/trend/${deptCode}`)
  },

  // Alerts
  getAlerts(deptCode) {
    return api.get(`/alert/${deptCode}`)
  },

  // Inference
  inferCause(deptCode, currentDDD, trend, context) {
    return api.post('/infer', {
      dept_code: deptCode,
      current_ddd: currentDDD,
      trend: trend,
      external_context: context || {}
    })
  },

  // Simulation
  simulate(deptCode, reductions) {
    return api.post('/simulate', {
      dept_code: deptCode,
      reductions: reductions
    })
  },

  // Reports
  getReport(simulationId) {
    return api.get(`/report/${simulationId}`)
  },

  // Health check
  health() {
    return api.get('/health', { baseURL: '' })
  }
}