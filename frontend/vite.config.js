import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// В разработке запросы /api и /ws проксируются на Go-сервер.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
})
