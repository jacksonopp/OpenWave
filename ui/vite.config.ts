import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { TanStackRouterVite } from '@tanstack/router-plugin/vite'

export default defineConfig({
  plugins: [TanStackRouterVite({ routesDirectory: './src/routes', generatedRouteTree: './src/routeTree.gen.ts' }), react()],
  base: '/',
  build: {
    outDir: '../internal/adminui/dist',
    emptyOutDir: true,
  },
  server: {
    allowedHosts: true,
    proxy: {
      '/stations': 'http://localhost:8080',
      '/admin/stations': 'http://localhost:8080',
      '/admin/channels': 'http://localhost:8080',
      '/admin/registrations': 'http://localhost:8080',
      '/admin/logs': 'http://localhost:8080',
      '/.well-known': 'http://localhost:8080',
      '/register': 'http://localhost:8080',
    },
  },
})
