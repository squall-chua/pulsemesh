// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  future: {
    compatibilityVersion: 4
  },
  compatibilityDate: '2024-11-01',
  devtools: { enabled: true },
  
  // Ensure Nuxt 4 directory structure is correctly recognized
  srcDir: 'app',
  
  css: [
    '~/assets/css/tokens.css',
    '~/assets/css/main.css'
  ],
  modules: [
    '@pinia/nuxt',
    '@vueuse/nuxt'
  ],
  runtimeConfig: {
    public: {
      apiBase: process.env.API_BASE || 'http://localhost:8080',
      wsBase: process.env.WS_BASE || 'ws://localhost:8080/ws'
    }
  },
  app: {
    head: {
      title: 'PulseMesh — Full-Mesh WebRTC',
      meta: [
        { name: 'description', content: 'Small-scale and robust WebRTC project with PulseMesh architecture.' }
      ]
    }
  }
})
