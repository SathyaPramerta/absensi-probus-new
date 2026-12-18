import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { apiRequest } from '@/services/api'

const STORAGE_KEY = 'absensi_probus_auth'

function loadStoredSession() {
  for (const storage of [window.localStorage, window.sessionStorage]) {
    try {
      const raw = storage.getItem(STORAGE_KEY)
      if (!raw) continue
      const parsed = JSON.parse(raw)
      if (parsed?.token) {
        return parsed
      }
    } catch {
      storage.removeItem(STORAGE_KEY)
    }
  }
  return null
}

function clearStoredSession() {
  window.localStorage.removeItem(STORAGE_KEY)
  window.sessionStorage.removeItem(STORAGE_KEY)
}

export const useAuthStore = defineStore('auth', () => {
  const initial = loadStoredSession()

  const token = ref(initial?.token || '')
  const user = ref(initial?.user || null)

  const isAuthenticated = computed(() => Boolean(token.value))
  const isAdmin = computed(() => user.value?.role === 'admin')
  const isStaff = computed(() => user.value?.role === 'staff')
  const isLeader = computed(() => Boolean(user.value?.is_leader))

  function persistSession(remember = true) {
    clearStoredSession()
    const targetStorage = remember ? window.localStorage : window.sessionStorage
    targetStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        token: token.value,
        user: user.value,
      }),
    )
  }

  async function loginStaff({ email, pin, remember = true }) {
    const res = await apiRequest('/auth/login', {
      method: 'POST',
      body: { email: email.trim(), pin },
    })
    const data = res?.data
    token.value = data.access_token
    user.value = data.user
    persistSession(remember)
    return data
  }

  async function loginAdmin({ email, password, remember = true }) {
    const res = await apiRequest('/auth/admin/login', {
      method: 'POST',
      body: { email: email.trim(), password },
    })
    const data = res?.data
    token.value = data.access_token
    user.value = data.user
    persistSession(remember)
    return data
  }

  async function fetchMe() {
    if (!token.value) return null
    const res = await apiRequest('/auth/me', { token: token.value })
    user.value = res?.data || null
    persistSession(Boolean(window.localStorage.getItem(STORAGE_KEY)))
    return user.value
  }

  function logout() {
    token.value = ''
    user.value = null
    clearStoredSession()
  }

  return {
    token,
    user,
    isAuthenticated,
    isAdmin,
    isStaff,
    isLeader,
    loginStaff,
    loginAdmin,
    fetchMe,
    logout,
  }
})
