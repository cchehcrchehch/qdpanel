import { defineStore } from 'pinia'
import { api, type Feature, type Setting } from '@/api'

export type ThemeMode = 'dark' | 'light'

const THEME_KEY = 'qd_theme'

export function applyThemeToDOM(theme: ThemeMode) {
  document.documentElement.classList.toggle('dark', theme === 'dark')
  document.documentElement.dataset.theme = theme
  try {
    localStorage.setItem(THEME_KEY, theme)
  } catch {}
}

export function initialTheme(): ThemeMode {
  const saved = localStorage.getItem(THEME_KEY)
  return saved === 'light' ? 'light' : 'dark'
}

export const useAppStore = defineStore('app', {
  state: () => ({
    features: [] as Feature[],
    virtualized: false,
    settings: null as Setting | null,
    loaded: false,
    theme: initialTheme() as ThemeMode
  }),
  getters: {
    proMode: (state) => !!state.settings?.pro_mode,
    feature(): (key: string) => Feature | undefined {
      return (key: string) => this.features.find((f) => f.key === key)
    },
    compatible(): (key: string) => boolean {
      return (key: string) => {
        const f = this.features.find((x) => x.key === key)
        return !!f && f.compatible
      }
    },
    installed(): (key: string) => boolean {
      return (key: string) => {
        const f = this.features.find((x) => x.key === key)
        return !!f && f.compatible && f.installed
      }
    }
  },
  actions: {
    applyTheme(theme: ThemeMode) {
      this.theme = theme
      applyThemeToDOM(theme)
    },
    async toggleTheme() {
      const next: ThemeMode = this.theme === 'dark' ? 'light' : 'dark'
      this.applyTheme(next)
      if (this.settings) {
        this.settings.theme = next
        api.updateSettings({ ...this.settings, theme: next }).catch(() => {})
      }
    },
    async setTheme(theme: ThemeMode, persist = true) {
      this.applyTheme(theme)
      if (persist && this.settings) {
        this.settings.theme = theme
        await api.updateSettings({ ...this.settings, theme }).catch(() => {})
      }
    },
    async load() {
      const [cap, settings] = await Promise.all([api.capabilities(), api.settings()])
      this.features = cap.features
      this.virtualized = cap.virtualized
      this.settings = settings
      this.loaded = true
      const serverTheme: ThemeMode = settings.theme === 'light' ? 'light' : 'dark'
      this.applyTheme(serverTheme)
    },
    async refresh() {
      const cap = await api.capabilities()
      this.features = cap.features
      this.virtualized = cap.virtualized
    }
  }
})
