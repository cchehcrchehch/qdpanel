import { defineStore } from 'pinia'
import { api } from '@/api'
import { TOKEN_KEY } from '@/api/http'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) || '',
    user: null as { username: string; role: string; security_entry?: string; version?: string } | null
  }),
  getters: {
    loggedIn: (s) => !!s.token
  },
  actions: {
    async login(username: string, password: string, pairKey = '') {
      const res = await api.login(username, password, pairKey)
      this.token = res.token
      this.user = res.user
      localStorage.setItem(TOKEN_KEY, res.token)
    },
    async fetchMe() {
      this.user = await api.me()
      return this.user
    },
    logout() {
      api.logout().catch(() => {})
      this.token = ''
      this.user = null
      localStorage.removeItem(TOKEN_KEY)
    }
  }
})
