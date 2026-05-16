<template>
  <div class="trend-chart">
    <div v-if="!data || data.length === 0" class="no-data">暂无趋势数据</div>
    <div v-else class="chart-container">
      <div class="chart-info">
        <span>最近 {{ data.length }} 天 DDD 趋势</span>
      </div>
      <div class="bars">
        <div
          v-for="(point, index) in data"
          :key="index"
          class="bar-wrapper"
        >
          <div
            class="bar"
            :style="{ height: getBarHeight(point.ddd_value) + 'px' }"
            :class="getAlertClass(point.alert_level)"
          >
            <span class="bar-value">{{ point.ddd_value.toFixed(1) }}</span>
          </div>
          <span class="bar-date">{{ formatDate(point.date) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  data: {
    type: Array,
    default: () => []
  }
})

const maxDDD = computed(() => {
  if (!props.data || props.data.length === 0) return 100
  return Math.max(...props.data.map(p => p.ddd_value), 100)
})

const getBarHeight = (value) => {
  return Math.max(10, (value / maxDDD.value) * 150)
}

const getAlertClass = (level) => {
  return {
    'alert-normal': level === 'normal' || !level,
    'alert-attention': level === 'attention',
    'alert-warning': level === 'warning',
    'alert-severe': level === 'severe'
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getMonth() + 1}/${d.getDate()}`
}
</script>

<style scoped>
.trend-chart {
  min-height: 200px;
}
.no-data {
  text-align: center;
  color: #999;
  padding: 60px 0;
}
.chart-container {
  width: 100%;
}
.chart-info {
  margin-bottom: 10px;
  font-size: 14px;
  color: #666;
}
.bars {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  height: 180px;
  padding: 10px 0;
}
.bar-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
}
.bar {
  width: 20px;
  background: #4CAF50;
  border-radius: 4px 4px 0 0;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  min-height: 20px;
  transition: height 0.3s;
}
.bar-value {
  font-size: 10px;
  color: #fff;
  padding-top: 2px;
}
.bar-date {
  font-size: 10px;
  color: #666;
  margin-top: 4px;
}
.alert-normal { background: #4CAF50; }
.alert-attention { background: #FF9800; }
.alert-warning { background: #f44336; }
.alert-severe { background: #9C27B0; }
</style>