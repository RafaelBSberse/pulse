import { defineStore } from 'pinia'
import { api, ApiError, NetworkError } from '@/lib/api'

export const useAuth = defineStore('auth', {
  state: () => ({
    ready: false,
    setup: true, // has the account been created?
    authenticated: false,
    name: '',
    offline: false,
  }),
  actions: {
    async init() {
      try {
        const s = await api.status()
        this.setup = s.setup
        this.authenticated = s.authenticated
        this.name = s.name ?? ''
        this.offline = false
      } catch (e) {
        if (e instanceof NetworkError) {
          // Offline: trust the last known login if there is cached data.
          this.offline = true
          this.authenticated = localStorage.getItem('pulso:state') !== null
          this.setup = true
        } else {
          throw e
        }
      } finally {
        this.ready = true
      }
    },
    async createAccount(name: string, password: string) {
      await api.setup(name, password)
      await this.init()
    },
    async login(password: string) {
      await api.login(password)
      await this.init()
    },
    async logout() {
      try {
        await api.logout()
      } catch (e) {
        if (!(e instanceof NetworkError) && !(e instanceof ApiError)) throw e
      }
      this.authenticated = false
      localStorage.removeItem('pulso:state')
      localStorage.removeItem('pulso:pack')
    },
    expire() {
      this.authenticated = false
    },
  },
})
