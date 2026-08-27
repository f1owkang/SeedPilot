<script setup>
import { ref } from 'vue'
import { showToast } from 'vant'
import { setToken, clearToken, getToken, request, ApiError } from '../api.js'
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
      <h1 class="login-title">SeedPilot</h1>
      <p class="login-hint">{{ t('login.checkHint') }}</p>
      <van-field v-model="input" :placeholder="t('login.placeholder')" clearable
                 :type="showToken ? 'text' : 'password'" @keyup.enter="enter">
        <template #right-icon>
          <span class="eye" @click="showToken = !showToken">
            <van-icon :name="showToken ? 'closed-eye' : 'eye-o'" />
          </span>
        </template>
      </van-field>
      <van-button type="primary" block :loading="checking" style="margin-top:16px" @click="enter">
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
  background: linear-gradient(160deg, #1989fa 0%, #07c160 100%);
}
.login-card {
  width: 320px;
  max-width: 88vw;
  background: #fff;
  border-radius: 12px;
  padding: 28px 20px 24px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.15);
}
.login-title {
  margin: 0 0 4px;
  text-align: center;
  color: #323233;
}
.login-hint {
  margin: 0 0 16px;
  text-align: center;
  color: #969799;
  font-size: 13px;
}
.login-error { margin-top:12px; padding:8px 12px; border-radius:8px; background:#fdeced; color:#ee0a24; font-size:13px; }
.login-hint-toggle { margin-top:14px; text-align:center; color:#969799; font-size:12px; cursor:pointer; user-select:none; }
.login-guide p { color:#646566; font-size:12px; margin:6px 0; word-break:break-all; }
.cmd-row { display:flex; align-items:center; gap:8px; background:#f2f3f5; padding:6px 10px; border-radius:6px; }
.cmd-row code { flex:1; font-size:11px; word-break:break-all; }
.copy-btn { color:#1989fa; cursor:pointer; white-space:nowrap; }
.eye { cursor:pointer; display:inline-flex; align-items:center; }
@media (prefers-color-scheme: dark) { /* Task 4 接入变量后此段删除 */ }
</style>
