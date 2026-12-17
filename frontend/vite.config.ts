import { readFileSync } from 'node:fs';
import { defineConfig, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';

function servePublicPreview(): Plugin {
  const source = new URL('./preview/index.html', import.meta.url);
  return {
    name: 'pvo-public-preview',
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        const path = request.url?.split('?')[0];
        if (path !== '/' && path !== '/prototype/index.html' && path !== '/preview/') return next();
        response.setHeader('Content-Type', 'text/html; charset=utf-8');
        response.end(readFileSync(source));
      });
    },
  };
}

export default defineConfig(({ mode }) => ({
  plugins: [react(), mode === 'pages-preview' && servePublicPreview()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: { '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false } },
  },
}));
