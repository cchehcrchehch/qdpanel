import { defineStore } from 'pinia'
import { api, type Feature, type Setting } from '@/api'

export const useAppStore = defineStore('app', {
  state: () => ({
    features: [] as Feature[],
    virtualized: false,
    settings: null as Setting | null,
    loaded: false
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
    async load() {
      const [cap, settings] = await Promise.all([api.capabilities(), api.settings()])
      this.features = cap.features
      this.virtualized = cap.virtualized
      this.settings = settings
      this.loaded = true
    },
    async refresh() {
      const cap = await api.capabilities()
      this.features = cap.features
      this.virtualized = cap.virtualized
    }
  }
})
