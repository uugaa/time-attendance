import { defineStore } from 'pinia'
import type { LoginResp, MeResp, ResponseWrapper, Role } from '~~/shared/types/api'

const TOKEN_KEY = 'ta_access_token'
const REFRESH_KEY = 'ta_refresh_token'

/**
 * Нэвтрэлтийн төлөв.
 *
 * ⚠ Энэ store дэх эрхийн шалгалт нь ЗӨВХӨН UI тав тухын төлөө —
 * жинхэнэ хамгаалалт backend дээр (§45).
 */
export const useAuthStore = defineStore('auth', {
  state: () => ({
    accessToken: '' as string,
    refreshToken: '' as string,
    profile: null as MeResp | null,
    mustChangePassword: false,
    ready: false,
  }),

  getters: {
    isAuthenticated: (s) => !!s.accessToken,
    role: (s): Role | null => s.profile?.role ?? null,
    isSuper: (s) => s.profile?.role === 'super',

    /** Байгууллагын хэмжээнд бүх объект харах эсэх (§5). */
    seesAllSites: (s) =>
      s.profile ? ['super', 'hr', 'accountant'].includes(s.profile.role) : false,

    displayName: (s) => s.profile?.full_name || s.profile?.username || '',
  },

  actions: {
    /** Хөтөч дээр хадгалагдсан токеныг сэргээнэ (SPA дахин ачаалахад). */
    restore() {
      if (import.meta.server) return
      this.accessToken = localStorage.getItem(TOKEN_KEY) || ''
      this.refreshToken = localStorage.getItem(REFRESH_KEY) || ''
    },

    persist() {
      if (import.meta.server) return
      if (this.accessToken) localStorage.setItem(TOKEN_KEY, this.accessToken)
      else localStorage.removeItem(TOKEN_KEY)

      if (this.refreshToken) localStorage.setItem(REFRESH_KEY, this.refreshToken)
      else localStorage.removeItem(REFRESH_KEY)
    },

    clear() {
      this.accessToken = ''
      this.refreshToken = ''
      this.profile = null
      this.mustChangePassword = false
      this.persist()
    },

    apply(data: LoginResp) {
      this.accessToken = data.access_token
      this.refreshToken = data.refresh_token
      this.profile = data.profile
      this.mustChangePassword = data.must_change_password
      this.persist()
    },

    async login(username: string, password: string) {
      const { request } = useApi()
      const data = await request<LoginResp>('/auth/login', { username, password })
      this.apply(data)
    },

    async loadProfile() {
      const { request } = useApi()
      this.profile = await request<MeResp>('/auth/me')
    },

    /**
     * Токен сэргээх. `useApi`-аас дуудагдах тул мөчлөгт хамаарал үүсгэхгүйн
     * тулд $fetch-ийг шууд ашиглана.
     */
    async refresh(): Promise<boolean> {
      if (!this.refreshToken) return false
      const config = useRuntimeConfig()
      try {
        const raw = await $fetch<ResponseWrapper<LoginResp>>('/auth/refresh', {
          baseURL: config.public.apiBase,
          method: 'POST',
          body: { refresh_token: this.refreshToken },
          ignoreResponseError: true,
        })
        if (raw?.status !== 'success') {
          this.clear()
          return false
        }
        this.apply(raw.result)
        return true
      } catch {
        this.clear()
        return false
      }
    },

    async logout() {
      const { request } = useApi()
      try {
        await request('/auth/logout', { refresh_token: this.refreshToken })
      } catch {
        // Сервер хариу өгөхгүй байсан ч локал төлөвийг цэвэрлэнэ
      }
      this.clear()
      await navigateTo('/login')
    },

    async changePassword(oldPassword: string, newPassword: string) {
      const { request } = useApi()
      await request('/auth/change-password', {
        old_password: oldPassword,
        new_password: newPassword,
      })
      // Сервер токеныг хүчингүй болгосон — дахин нэвтэрнэ
      this.clear()
    },

    /** Апп ачаалахад нэг удаа: токен сэргээж профайл татна. */
    async init() {
      if (this.ready) return
      this.restore()
      if (this.accessToken) {
        try {
          await this.loadProfile()
        } catch {
          this.clear()
        }
      }
      this.ready = true
    },
  },
})
