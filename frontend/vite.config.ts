import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: { outDir: '../internal/api/dist', emptyOutDir: false },
  server: { port: 3000, strictPort: true, proxy: { '/api': 'http://localhost:8080' } },
})
