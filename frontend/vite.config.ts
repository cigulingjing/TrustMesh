import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

/**
 * 配置前端开发服务器，并通过本地 proxy 访问 Go Gateway，避免浏览器 CORS 干扰演示。
 */
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/trustmesh-api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/trustmesh-api/, ''),
      },
    },
  },
});
