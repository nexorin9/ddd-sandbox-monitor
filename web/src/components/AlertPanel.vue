<template>
  <div class="alert-panel">
    <div v-if="!alerts || alerts.length === 0" class="no-data">暂无警报</div>
    <div v-else class="alert-list">
      <div
        v-for="(alert, index) in alerts"
        :key="index"
        class="alert-item"
        :class="'alert-' + alert.level"
      >
        <div class="alert-header">
          <span class="alert-level">{{ getLevelLabel(alert.level) }}</span>
          <span class="alert-time">{{ alert.timestamp || alert.time }}</span>
        </div>
        <div class="alert-message">{{ alert.message || alert.details }}</div>
        <div v-if="alert.score" class="alert-score">异常评分: {{ alert.score.toFixed(2) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  alerts: {
    type: Array,
    default: () => []
  }
})

const getLevelLabel = (level) => {
  const labels = {
    normal: '正常',
    attention: '关注',
    warning: '警告',
    severe: '严重'
  }
  return labels[level] || level
}
</script>

<style scoped>
.alert-panel {
  min-height: 150px;
}
.no-data {
  text-align: center;
  color: #999;
  padding: 40px 0;
}
.alert-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.alert-item {
  padding: 12px;
  border-radius: 4px;
  border-left: 4px solid;
}
.alert-normal {
  background: #E8F5E9;
  border-color: #4CAF50;
}
.alert-attention {
  background: #FFF3E0;
  border-color: #FF9800;
}
.alert-warning {
  background: #FFEBEE;
  border-color: #f44336;
}
.alert-severe {
  background: #F3E5F5;
  border-color: #9C27B0;
}
.alert-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}
.alert-level {
  font-weight: bold;
}
.alert-time {
  font-size: 12px;
  color: #666;
}
.alert-message {
  font-size: 14px;
  color: #333;
}
.alert-score {
  font-size: 12px;
  color: #666;
  margin-top: 4px;
}
</style>