import { ref } from 'vue'

const KEY = 'sp_theme'
const stored = localStorage.getItem(KEY)
const theme = ref(stored === 'dark' || stored === 'light'
  ? stored
  : (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'))

function apply(val) {
  document.documentElement.dataset.theme = val
  window.dispatchEvent(new CustomEvent('sp-theme-change', { detail: val }))
}
apply(theme.value)

export function useTheme() {
  function toggle() {
    theme.value = theme.value === 'dark' ? 'light' : 'dark'
    localStorage.setItem(KEY, theme.value)
    apply(theme.value)
  }
  return { theme, toggle }
}
