import { defineConfig } from '@playwright/test'

const baseURL = 'http://127.0.0.1:4173'
const downloadServerURL = 'http://127.0.0.1:4174'

export default defineConfig({
  testDir: './test/browser',
  use: { baseURL, browserName: 'chromium' },
  webServer: [
    {
      command: 'node test/browser/downloadServer.mjs',
      port: 4174,
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4173 --strictPort',
      url: baseURL,
      env: { API_TARGET: downloadServerURL },
    },
  ],
})
