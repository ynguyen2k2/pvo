import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig, type Plugin } from 'vite';
import react from '@vitejs/plugin-react';

function copyPrototype(): Plugin {
  const source = process.env.PVO_PROTOTYPE_SOURCE
    ? resolve(process.env.PVO_PROTOTYPE_SOURCE)
    : fileURLToPath(new URL('../index.html', import.meta.url));
  const fileName = 'prototype/index.html';

  return {
    name: 'pvo-copy-prototype',
    generateBundle() {
      this.emitFile({ type: 'asset', fileName, source: readFileSync(source) });
    },
    configureServer(server) {
      server.middlewares.use('/' + fileName, (_request, response) => {
        response.setHeader('Content-Type', 'text/html; charset=utf-8');
        response.end(readFileSync(source));
      });
    },
  };
}

export default defineConfig(({ mode }) => ({
  plugins: [react(), mode === 'pages-preview' && copyPrototype()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: { '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false } },
  },
}));
