import zhCN from './zh-CN.js'

const tables = { 'zh-CN': zhCN }
let lang = 'zh-CN'

export function t(path) {
  return path.split('.').reduce((obj, k) => obj?.[k], tables[lang]) ?? path
}

export function setLang(l) {
  if (tables[l]) lang = l
}
