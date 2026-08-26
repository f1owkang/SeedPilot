<script setup>
import { NForm, NFormItem, NInput, NInputNumber } from 'naive-ui'

defineProps({ cfg: { type: Object, required: true } })
</script>

<template>
  <n-form label-placement="left" label-width="110">
    <n-form-item label="辅种间隔(分)">
      <n-input-number v-model:value="cfg.interval_minutes" :min="1" style="width: 180px" />
    </n-form-item>
    <n-form-item label="数据目录">
      <n-input v-model:value="cfg.data_root" placeholder="/data 或 D:\seedpilot" />
    </n-form-item>
  </n-form>
</template>
