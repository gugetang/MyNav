// 同源 API 封装，base /api/v1/
const BASE = '/api/v1'
const TOKEN_KEY = 'mynav_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

async function request(path, { method = 'GET', body, auth = false } = {}) {
  const headers = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (auth) {
    const token = getToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(BASE + path, {
    method,
    headers,
    credentials: 'include',
    body: body === undefined ? undefined : JSON.stringify(body)
  })
  if (res.status === 204) return null
  const text = await res.text()
  let data = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = text
    }
  }
  if (!res.ok) {
    const msg =
      (data && typeof data === 'object' && (data.message || data.error)) ||
      `请求失败 (${res.status})`
    const err = new Error(msg)
    err.status = res.status
    throw err
  }
  return data
}

export const api = {
  // 公开
  publicData: () => request('/public/data'),
  // 认证
  me: () => request('/auth/me'),
  setup: (username, password) =>
    request('/auth/setup', { method: 'POST', body: { username, password } }),
  login: (username, password) =>
    request('/auth/login', { method: 'POST', body: { username, password } }),
  logout: () => request('/auth/logout', { method: 'POST', auth: true }),
  // 分组
  listGroups: () => request('/groups', { auth: true }),
  createGroup: (name) =>
    request('/groups', { method: 'POST', auth: true, body: { name } }),
  updateGroup: (id, name) =>
    request(`/groups/${id}`, { method: 'PUT', auth: true, body: { name } }),
  deleteGroup: (id) =>
    request(`/groups/${id}`, { method: 'DELETE', auth: true }),
  orderGroups: (ids) =>
    request('/groups/order', { method: 'POST', auth: true, body: { ids } }),
  // 站点
  listSites: () => request('/sites', { auth: true }),
  createSite: (site) =>
    request('/sites', { method: 'POST', auth: true, body: site }),
  updateSite: (id, site) =>
    request(`/sites/${id}`, { method: 'PUT', auth: true, body: site }),
  deleteSite: (id) => request(`/sites/${id}`, { method: 'DELETE', auth: true }),
  orderSites: (groupId, ids) =>
    request('/sites/order', {
      method: 'POST',
      auth: true,
      body: { group_id: groupId, ids }
    }),
  // 设置
  getSettings: () => request('/settings', { auth: true }),
  updateSettings: (patch) =>
    request('/settings', { method: 'PUT', auth: true, body: patch }),
  // 备份
  exportBackup: async () => {
    const res = await fetch(BASE + '/backup/export', {
      credentials: 'include',
      headers: getToken()
        ? { Authorization: `Bearer ${getToken()}` }
        : {}
    })
    if (!res.ok) throw new Error(`导出失败 (${res.status})`)
    return await res.blob()
  },
  importBackup: (data) =>
    request('/backup/import', { method: 'POST', auth: true, body: data })
}
