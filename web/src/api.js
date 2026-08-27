const TOKEN_KEY = 'sp_token'
const BASE = '/api'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

export class ApiError extends Error {
  constructor(kind, message) {
    super(message)
    this.kind = kind
  }
}

export async function request(path, { method = 'GET', body } = {}) {
  const headers = {}
  const token = getToken()
  if (token) headers['X-SeedPilot-Token'] = token
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let res
  try {
    res = await fetch(BASE + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body)
    })
  } catch {
    throw new ApiError('network', '网络异常')
  }
  if (res.status === 401) {
    clearToken()
    window.dispatchEvent(new CustomEvent('sp-unauthorized'))
    throw new ApiError('unauthorized', 'unauthorized')
  }
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  if (!res.ok) {
    throw new ApiError('server', (data && data.error) || `HTTP ${res.status}`)
  }
  return data
}
