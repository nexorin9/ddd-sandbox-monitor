<template>
  <div class="simulation-panel">
    <div class="controls">
      <div class="control-group">
        <label>科室: {{ deptCode || '请选择' }}</label>
      </div>
      <div class="control-group">
        <label>减少百分比:</label>
        <input
          type="range"
          v-model="reductionPercent"
          min="0"
          max="100"
          @input="onReductionChange"
        />
        <span>{{ reductionPercent }}%</span>
      </div>
      <div class="control-group">
        <button @click="runSimulation" :disabled="!deptCode || simulating">
          {{ simulating ? '模拟中...' : '运行演练' }}
        </button>
      </div>
    </div>

    <div v-if="simulating" class="loading">模拟中...</div>
    <div v-else-if="result" class="result">
      <h4>模拟结果</h4>
      <div class="result-item">
        <span>原始 DDD:</span>
        <span>{{ result.original_ddd }}</span>
      </div>
      <div class="result-item">
        <span>模拟后 DDD:</span>
        <span>{{ result.simulated_ddd }}</span>
      </div>
      <div class="result-item">
        <span>变化:</span>
        <span :class="getChangeClass(result.change_percent)">
          {{ result.change_percent > 0 ? '+' : '' }}{{ result.change_percent.toFixed(2) }}%
        </span>
      </div>
      <div v-if="result.breakdown" class="breakdown">
        <h5>药品明细</h5>
        <div v-for="(item, idx) in result.breakdown" :key="idx" class="breakdown-item">
          <span>{{ item.drug_name || item.drug_code }}</span>
          <span>{{ item.original_contribution }} → {{ item.simulated_contribution }}</span>
        </div>
      </div>
      <div class="actions">
        <button @click="generateReport">生成报告</button>
      </div>
    </div>
    <div v-else class="no-data">选择科室并设置减少百分比后运行演练</div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import api from '../api/index.js'

const props = defineProps({
  deptCode: {
    type: String,
    default: ''
  }
})

const reductionPercent = ref(20)
const result = ref(null)
const simulating = ref(false)

const onReductionChange = () => {
  // Real-time preview could be added here
}

const runSimulation = async () => {
  if (!props.deptCode) return

  simulating.value = true
  result.value = null

  try {
    const res = await api.simulate(props.deptCode, [{
      reduction_percent: reductionPercent.value
    }])
    result.value = res.data
  } catch (e) {
    alert('模拟失败: ' + e.message)
  } finally {
    simulating.value = false
  }
}

const getChangeClass = (change) => {
  if (change < 0) return 'change-negative'
  if (change > 0) return 'change-positive'
  return ''
}

const generateReport = () => {
  if (result.value && result.value.simulation_id) {
    window.open(`/api/v1/report/${result.value.simulation_id}`, '_blank')
  }
}
</script>

<style scoped>
.simulation-panel {
  padding: 10px;
}
.controls {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}
.control-group {
  display: flex;
  align-items: center;
  gap: 8px;
}
.control-group label {
  min-width: 80px;
}
.control-group input[type="range"] {
  flex: 1;
}
button {
  padding: 8px 16px;
  background: #2196F3;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}
button:disabled {
  background: #ccc;
}
.loading, .no-data {
  text-align: center;
  color: #999;
  padding: 40px 0;
}
.result {
  background: #f9f9f9;
  border-radius: 4px;
  padding: 12px;
}
.result h4 {
  margin: 0 0 12px 0;
}
.result-item {
  display: flex;
  justify-content: space-between;
  padding: 4px 0;
}
.change-negative { color: #4CAF50; }
.change-positive { color: #f44336; }
.breakdown {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #ddd;
}
.breakdown h5 {
  margin: 0 0 8px 0;
  font-size: 14px;
}
.breakdown-item {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  padding: 2px 0;
}
.actions {
  margin-top: 12px;
}
</style>