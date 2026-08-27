<script setup>
import { ref } from 'vue'
import { showToast } from 'vant'
import { setToken, clearToken, request, ApiError } from '../api.js'
import { t } from '../i18n/index.js'

const emit = defineEmits(['ok'])
const input = ref('')
const checking = ref(false)
const errMsg = ref('')
const hintOpen = ref(false)
const showToken = ref(false)

async function enter() {
  const tk = input.value.trim()
  if (!tk || checking.value) return
  checking.value = true
  errMsg.value = ''
  setToken(tk)
  try {
    await request('/status')
    input.value = ''
    emit('ok')
  } catch (e) {
    clearToken()
    if (e instanceof ApiError && e.kind === 'network') errMsg.value = t('login.errNetwork')
    else if (e instanceof ApiError && e.kind === 'unauthorized') errMsg.value = t('login.errUnauthorized')
    else errMsg.value = e.message || t('login.errUnauthorized')
  } finally {
    checking.value = false
  }
}

async function copyCmd() {
  try {
    await navigator.clipboard.writeText(t('login.dockerCmd'))
    showToast({ message: t('login.copied'), position: 'bottom' })
  } catch {}
}
</script>

<template>
  <div class="login-wrap">
    <div class="login-card">
      <div class="login-brand">
        <span class="logo-tile">🌱</span>
        <h1 class="login-title">{{ t('login.title') }}</h1>
      </div>
      <p class="login-hint">{{ t('login.checkHint') }}</p>
      <van-field v-model="input" :placeholder="t('login.placeholder')" clearable
                 :type="showToken ? 'text' : 'password'" @keyup.enter="enter">
        <template #right-icon>
          <span class="eye" @click="showToken = !showToken">
            <van-icon :name="showToken ? 'closed-eye' : 'eye-o'" />
          </span>
        </template>
      </van-field>
      <van-button type="primary" block :loading="checking" style="margin-top:20px" @click="enter">
        {{ t('login.submit') }}
      </van-button>
      <div v-if="errMsg" class="login-error">{{ errMsg }}</div>
      <div class="login-hint-toggle" @click="hintOpen = !hintOpen">
        {{ t('login.hintTitle') }} <span>{{ hintOpen ? '▲' : '▼' }}</span>
      </div>
      <div v-if="hintOpen" class="login-guide">
        <p>1. {{ t('login.hintLog') }}</p>
        <p>2. {{ t('login.hintDocker') }}</p>
        <div class="cmd-row">
          <code>{{ t('login.dockerCmd') }}</code>
          <span class="copy-btn" @click="copyCmd">{{ t('login.copy') }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background:
    radial-gradient(900px 480px at 50% -80px, var(--sp-primary-soft), transparent 70%),
    var(--sp-bg);
}
.login-card {
  width: 380px;
  max-width: 92vw;
  background: var(--sp-card);
  border: 1px solid var(--sp-border);
  border-radius: 16px;
  padding: 32px;
  box-shadow: var(--shadow-card-hover);
}
.login-brand {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-bottom: 2px;
}
.logo-tile {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: var(--sp-primary-soft);
  font-size: 22px;
}
.login-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--sp-text);
}
.login-hint {
  margin: 0 0 20px;
  text-align: center;
  color: var(--sp-text-3);
  font-size: 13px;
}
.login-error {
  margin-top: 14px; padding: 8px 12px; border-radius: var(--radius-btn);
  background: #fef2f2; color: #dc2626; font-size: 13px;
}
.login-hint-toggle {
  margin-top: 16px; text-align: center; color: var(--sp-text-3);
  font-size: 12px; cursor: pointer; user-select: none;
}
.login-guide p { color: var(--sp-text-sub); font-size: 12px; margin: 6px 0; word-break: break-all; }
.cmd-row {
  display:flex; align-items:center; gap:8px;
  background: var(--sp-inset); border: 1px solid var(--sp-border);
  padding:6px 10px; border-radius:6px;
}
.cmd-row code { flex:1; font-size:11px; word-break:break-all; color: var(--sp-text-sub); }
.copy-btn { color:var(--sp-primary); cursor:pointer; white-space:nowrap; }
.eye { cursor:pointer; display:inline-flex; align-items:center; color: var(--sp-text-3); }
</style>
