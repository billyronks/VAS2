import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    host: true,
    proxy: {
      '/api/v1/providers': {
        target: 'http://localhost:8095',
        changeOrigin: true
      },
      '/api/v1/operators': {
        target: 'http://localhost:8090',
        changeOrigin: true
      },
      '/api/v1/services': {
        target: 'http://localhost:8090',
        changeOrigin: true
      },
      '/api/v1/connections': {
        target: 'http://localhost:8090',
        changeOrigin: true
      }
    }
  }
});
