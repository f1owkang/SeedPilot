import { ref } from 'vue'

const isMobile = ref(
  typeof window !== 'undefined' ? window.matchMedia('(max-width: 640px)').matches : false
)

if (typeof window !== 'undefined') {
  window.matchMedia('(max-width: 640px)').addEventListener('change', (e) => {
    isMobile.value = e.matches
  })
}

export function useIsMobile() {
  return isMobile
}
