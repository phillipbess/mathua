import { execFileSync } from 'node:child_process'
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

describe('the exported offline page', () => {
  it.each(['0', '1'])('stamps the worker and keeps the right home for flag %s', flag => {
    const temp = mkdtempSync(join(tmpdir(), 'mathua-export-'))
    const out = join(temp, 'out')
    try {
      mkdirSync(out)
      for (const file of ['sw.js', 'offline.html']) {
        copyFileSync(join('public', file), join(out, file))
      }
      execFileSync(process.execPath, [resolve('scripts/stamp-sw.mjs')], {
        cwd: temp, windowsHide: true, env: { ...process.env, MATHUA_GRADE4: flag, SW_VERSION: 'test-run' },
      })
      const worker = readFileSync(join(out, 'sw.js'), 'utf8')
      const fallback = readFileSync(join(out, 'offline.html'), 'utf8')
      expect(worker).toContain("const VERSION = 'test-run'")
      if (flag === '1') {
        expect(worker).toContain("['/learn', '/offline']")
        expect(worker).toContain("new Request(url, { cache: 'reload' })")
        expect(fallback).toContain('Nightfall')
        expect(fallback).toContain('grown-up')
        expect(fallback).toContain('href="/learn"')
        expect(fallback).not.toMatch(/<script|https?:|back online/)
      } else {
        expect(worker).toContain("['/', '/offline']")
        expect(fallback).toBe(readFileSync('public/offline.html', 'utf8'))
      }
    } finally {
      rmSync(temp, { recursive: true, force: true })
    }
  })
})
