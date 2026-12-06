// Tiny fetch wrapper. The JWT is kept in localStorage.
//
// NOTE for later: storing an auth token somewhere JavaScript can read
// (localStorage) is itself a classic hardening gap -- any successful XSS on
// this app can read it and hand it to the attacker server, which is exactly
// what several of our demos do. Moving to an httpOnly cookie is a good
// bonus exercise once you've fixed the 19 attacks on the list, but it's
// intentionally left out of the main exercise so each demo stays focused on
// one specific flaw.

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

export function getToken() {
  return localStorage.getItem('xss_demo_token')
}

export function setToken(token) {
  localStorage.setItem('xss_demo_token', token)
}

export function clearToken() {
  localStorage.removeItem('xss_demo_token')
}

async function request(path, { method = 'GET', body, auth = false } = {}) {
  const headers = { 'Content-Type': 'application/json' }
  if (auth) {
    const token = getToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(`${BASE_URL}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  const data = text ? JSON.parse(text) : null
  if (!res.ok) {
    const message = (data && data.error) || `Request failed (${res.status})`
    throw new Error(message)
  }
  return data
}

export const api = {
  register: (email, password, displayName) =>
    request('/api/auth/register', { method: 'POST', body: { email, password, displayName } }),
  login: (email, password) =>
    request('/api/auth/login', { method: 'POST', body: { email, password } }),
  me: () => request('/api/auth/me', { auth: true }),
  updateProfile: (payload) => request('/api/auth/profile', { method: 'PUT', body: payload, auth: true }),
  publicUser: (id) => request(`/api/users/${id}/public`),

  hotels: () => request('/api/hotels'),
  hotel: (id) => request(`/api/hotels/${id}`),
  hotelReviews: (id) => request(`/api/hotels/${id}/reviews`),
  createReview: (hotelId, payload) =>
    request(`/api/hotels/${hotelId}/reviews`, { method: 'POST', body: payload, auth: true }),
  myReviews: () => request('/api/reviews/mine', { auth: true }),
  deleteReview: (id) => request(`/api/reviews/${id}`, { method: 'DELETE', auth: true }),
  reportReview: (id) => request(`/api/reviews/${id}/report`, { method: 'POST' }),

  search: (q) => request(`/api/search?q=${encodeURIComponent(q)}`),

  vulnFlags: () => request('/api/vuln-flags'),
  setVulnFlag: (key, enabled) =>
    request(`/api/admin/vuln-flags/${key}`, { method: 'PUT', body: { enabled }, auth: true }),

  adminAllReviews: () => request('/api/admin/reviews', { auth: true }),
  adminDeleteReview: (id) => request(`/api/admin/reviews/${id}`, { method: 'DELETE', auth: true }),
}

export const BASE_API_URL = BASE_URL
