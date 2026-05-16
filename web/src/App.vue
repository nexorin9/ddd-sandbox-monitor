<template>
  <div id="app">
    <h1>DDD 沙盘监控系统</h1>
    <Dashboard />
  </div>
</template>

<script setup>
import Dashboard from './components/Dashboard.vue'
</script>

<style>
#app {
  font-family: Arial, sans-serif;
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}
h1 {
  color: #333;
  text-align: center;
}
</style>