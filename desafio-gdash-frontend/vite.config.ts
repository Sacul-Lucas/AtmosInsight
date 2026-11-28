import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import path from 'path'

export default defineConfig(() => {
  const isDocker = process.env.DOCKER === 'true'

  return {
    base: '/AtmosInsight/',

    server: {
      open: !isDocker,
      host: isDocker ? '0.0.0.0' : 'localhost',
      port: 1000,

      proxy: {
        '/api': {
          target: isDocker
            ? 'http://backend-dev:1500'
            : 'http://localhost:1500',
          changeOrigin: true,
        },
      },
    },

    plugins: [
      react(),
      tailwindcss(),
    ],

    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
      },
    },
  }
})