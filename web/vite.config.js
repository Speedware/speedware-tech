import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';

const backend = process.env.BACKEND_URL || 'http://localhost:3000';

export default defineConfig({
  plugins: [vue()],
  build: { assetsInlineLimit: 0 },
  server: {
    fs: { allow: ['..'] },
    proxy: {
      '/api': backend,
      '/uploads': backend,
      '^/software/\\d+/download$': backend,
    },
  },
});
