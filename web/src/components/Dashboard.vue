<template>
  <div class="dashboard">
    <div class="header">
      <h2>科室 DDD 监控大屏</h2>
      <div class="dept-selector">
        <select v-model="selectedDept" @change="onDeptChange">
          <option value="">选择科室</option>
          <option value="呼吸内科">呼吸内科</option>
          <option value="普外科">普外科</option>
        </select>
      </div>
    </div>

    <div v-if="loading" class="loading">加载中...</div>
    <div v-else-if="error" class="error">{{ error }}</div>

    <div v-else class="dashboard-grid">
      <div class="card">
        <h3>趋势图表</h3>
        <TrendChart :data="trendData" />
      </div>

      <div class="card">
        <h3>警报面板</h3>
        <AlertPanel :alerts="alerts" />
      </div>

      <div class="card">
        <h3>演练沙盘</h3>
        <SimulationPanel :deptCode="selectedDept" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import TrendChart from './TrendChart.vue'
import AlertPanel from './AlertPanel.vue'
import SimulationPanel from './SimulationPanel.vue'
import api from '../api/index.js'

const selectedDept = ref('')
const trendData = ref([])
const alerts = ref([])
const loading = ref(false)
const error = ref('')

const loadData = async () => {
  if (!selectedDept.value) return

  loading.value = true
  error.value = ''

  try {
    const [trendRes, alertRes] = await Promise.all([
      api.getTrend(selectedDept.value),
      api.getAlerts(selectedDept.value)
    ])

    trendData.value = trendRes.data.trend || []
    alerts.value = alertRes.data.alerts || []
  } catch (e) {
    error.value = '加载数据失败: ' + e.message
  } finally {
    loading.value = false
  }
}

const onDeptChange = () => {
  loadData()
}

onMounted(() => {
  if (selectedDept.value) {
    loadData()
  }
})
</script>

<style scoped>
.dashboard {
  padding: 20px;
}
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.dept-selector select {
  padding: 8px 16px;
  font-size: 16px;
}
.loading, .error {
  text-align: center;
  padding: 40px;
}
.error {
  color: red;
}
.dashboard-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
  gap: 20px;
}
.card {
  background: #f5f5f5;
  border-radius: 8px;
  padding: 16px;
}
.card h3 {
  margin-top: 0;
  color: #333;
}
</style>