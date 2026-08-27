import { onMounted, onUnmounted } from 'vue'

export function usePolling(fn, ms) {
  let timer = null
  const run = () => fn()
  const startTimer = () => { if (!timer) timer = setInterval(run, ms) }
  const stopTimer = () => { clearInterval(timer); timer = null }
  const onVis = () => {
    if (document.hidden) stopTimer()
    else { run(); startTimer() }
  }
  onMounted(() => {
    document.addEventListener('visibilitychange', onVis)
    if (!document.hidden) startTimer()
  })
  onUnmounted(() => { document.removeEventListener('visibilitychange', onVis); stopTimer() })
}
