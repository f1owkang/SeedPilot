export function fmtSize(n) {
  if (!n || n <= 0) return '-'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i++ }
  const digits = i === 0 || v >= 100 ? 0 : v >= 10 ? 1 : 2
  return `${v.toFixed(digits)} ${units[i]}`
}

export function fmtTime(s) {
  return s ? new Date(s).toLocaleString() : '-'
}

export async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {}
}
