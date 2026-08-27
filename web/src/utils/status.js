export function resultTagType(s) {
  if (s === 'pushed') return 'success'
  if (s === 'failed') return 'danger'
  if (s === 'matched') return 'primary'
  return 'warning'
}

export function resultStatusLabel(s, t) {
  return t(`dashboard.f_${s}`) || s
}

export function torrentTagType(s) {
  if (s === 'seeding') return 'success'
  if (s === 'downloading') return 'primary'
  if (s === 'paused') return 'warning'
  return 'default'
}

export function torrentStatusLabel(s, t) {
  const key = `torrents.st_${s}`
  const v = t(key)
  return v === key ? s : v
}
