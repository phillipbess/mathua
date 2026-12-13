import { defineConfig } from '@playwright/test'

const baseURL = 'http://127.0.0.1:4319'
export default defineConfig({
  testDir: './grade4',
  workers: 1,
  timeout: 90_000,
  use: { baseURL, channel: process.env.GRADE4_CHANNEL || undefined, viewport: { width: 390, height: 844 }, hasTouch: true },
  webServer: {
    command: 'node node_modules/next/dist/bin/next dev --hostname 127.0.0.1 --port 4319',
    url: baseURL + '/goals?quiz=1',
    timeout: 120_000,
  },
})
