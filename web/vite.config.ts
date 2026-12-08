/// <reference types="vitest/config" />
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// Alvo do proxy de /api. Padrão: backend local na 8090 (ALCANCE_API muda, ex.: servidor de teste).
const alvoApi = process.env.ALCANCE_API ?? 'http://localhost:8090';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5180,
    strictPort: true,
    proxy: {
      '/api': {
        target: alvoApi,
        changeOrigin: false,
      },
    },
  },
  preview: {
    port: 5180,
    strictPort: true,
    proxy: {
      '/api': {
        target: alvoApi,
        changeOrigin: false,
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/testes/configuracao.ts'],
    css: false,
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
