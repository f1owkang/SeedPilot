<script setup>
import { useTheme } from '../composables/useTheme.js'
const { theme, toggle } = useTheme()
</script>
<template>
  <span class="theme-btn" role="button" :title="theme" @click.stop="toggle">
    <i class="ico-moon" v-if="theme === 'dark'"></i>
    <i class="ico-sun" v-else></i>
  </span>
</template>
<style scoped>
.theme-btn {
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border-radius: 50%;
}
.theme-btn:hover { background: var(--sp-thead); }
.theme-btn i { display: block; width: 14px; height: 14px; }
.ico-sun {
  background: var(--sp-warning);
  border-radius: 50%;
}
.ico-moon {
  background: var(--sp-text-sub);
  border-radius: 50%;
  -webkit-mask: radial-gradient(circle at 68% 32%, transparent 0 45%, #000 46%);
          mask: radial-gradient(circle at 68% 32%, transparent 0 45%, #000 46%);
}
</style>
