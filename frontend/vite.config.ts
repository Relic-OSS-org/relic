import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // The Go server (backend/, port 8000 by default) owns /api.
    proxy: { '/api': process.env.RELIC_API ?? 'http://localhost:8000' },
  },
})
