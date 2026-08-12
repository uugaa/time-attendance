import tailwindcss from '@tailwindcss/vite'

// Nuxt 4 — эх код `app/` дотор, `shared/` ба `server/` root дээр (§45).
export default defineNuxtConfig({
  compatibilityDate: '2026-01-01',
  devtools: { enabled: true },

  // Админ интерфэйс нь бүхэлдээ нэвтрэлтийн ард ажиллана. SPA горим нь
  // токеныг SSR рүү дамжуулах шаардлагагүй болгож, дэд бүтцийг хялбарчилна.
  // SEO шаардлагагүй (дотоод систем).
  ssr: false,

  modules: ['@pinia/nuxt'],
  css: ['~/assets/css/main.css'],

  // Production-д CDN-ээс хамаарахгүй — Tailwind локал bundle (§1)
  vite: {
    plugins: [tailwindcss()],
  },

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1',
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'mn' },
      title: 'Цаг бүртгэлийн систем',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      ],
    },
  },

  typescript: { strict: true },
})
