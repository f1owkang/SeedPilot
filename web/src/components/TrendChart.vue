<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { Chart, BarController, BarElement, LinearScale, CategoryScale, Legend, Tooltip } from 'chart.js'
import { t } from '../i18n/index.js'

Chart.register(BarController, BarElement, LinearScale, CategoryScale, Legend, Tooltip)

const props = defineProps({
  labels: Array,
  pushed: Array,
  failed: Array
})
const canvasRef = ref(null)
let chart = null

function cssVar(name, fallback) {
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return v || fallback
}

function render() {
  if (!canvasRef.value) return
  chart?.destroy()
  chart = new Chart(canvasRef.value, {
    type: 'bar',
    data: {
      labels: props.labels,
      datasets: [
        {
          label: t('dashboard.f_pushed'),
          data: props.pushed,
          backgroundColor: cssVar('--sp-success', '#10b981'),
          borderColor: cssVar('--sp-success', '#10b981'),
          borderWidth: 1
        },
        {
          label: t('dashboard.f_failed'),
          data: props.failed,
          backgroundColor: cssVar('--sp-danger', '#dc2626'),
          borderColor: cssVar('--sp-danger', '#dc2626'),
          borderWidth: 1
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      scales: {
        x: { stacked: true, ticks: { color: cssVar('--sp-text-sub', '#5c6470') }, grid: { display: false } },
        y: {
          stacked: true,
          beginAtZero: true,
          ticks: { precision: 0, color: cssVar('--sp-text-sub', '#5c6470') },
          grid: { color: 'rgba(127,127,127,.12)' }
        }
      },
      plugins: { legend: { labels: { color: cssVar('--sp-text', '#1a1d21'), boxWidth: 12 } } }
    }
  })
}

watch(() => [props.labels, props.pushed, props.failed], render, { deep: true })

onMounted(() => {
  render()
  window.addEventListener('sp-theme-change', render)
})
onUnmounted(() => {
  window.removeEventListener('sp-theme-change', render)
  chart?.destroy()
})
</script>

<template>
  <div class="trend-box"><canvas ref="canvasRef"></canvas></div>
</template>

<style scoped>
.trend-box {
  background: var(--sp-card);
  border: 1px solid var(--sp-border);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-card);
  padding: 16px;
  height: 260px;
  margin-bottom: 14px;
}
</style>
