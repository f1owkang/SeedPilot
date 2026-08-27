import { ref } from 'vue'

const isMobile = ref(
  typeof window !== 'undefined' ? window.matchMedia('(max-width: 768px)').matches : false
)

if (typeof window !== 'undefined') {
  window.matchMedia('(max-width: 768px)').addEventListener('change', (e) => {
    isMobile.value = e.matches
  })
}

export function useIsMobile() {
  return isMobile
}
