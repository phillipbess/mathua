import { spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { readFileSync, rmSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { chromium, expect, test, type BrowserContext, type Page } from '@playwright/test'

type Guest = 'routine' | 'alone' | 'lesson'
type Guests = Record<Guest, { ID: string; Token: string }>

// The Go test makes its own executable and an empty temporary directory
// available to this test. No restart switch exists in a shipping server.
test('recover work with the browser and the file-backed server restarted separately and together', async ({ baseURL }) => {
  test.setTimeout(210_000)
  const dir = process.env.GRADE4_CHILD_DIR
  const binary = process.env.GRADE4_CHILD_EXE
  const api = process.env.NEXT_PUBLIC_API_URL
  if (!dir || !binary || !api || !baseURL) throw new Error('Run through TestGrade4Browser')
  const ready = join(dir, 'ready')
  let engine: ChildProcess | undefined
  let ctx: BrowserContext | undefined
  let page: Page
  let backend = ''
  let starts = 0
  let dropReply = false
  let delivered = 0
  const errors: string[] = []

  async function stop() {
    if (!engine || engine.exitCode !== null || engine.signalCode !== null) return
    const exit = once(engine, 'exit')
    engine.kill('SIGKILL')
    await exit
    engine = undefined
  }

  async function restart() {
    await stop()
    rmSync(ready, { force: true })
    engine = spawn(binary!, ['-test.run=^TestGrade4RestartHost$', '-test.timeout=5m'], {
      cwd: resolve('../../internal/server'), windowsHide: true,
      env: { ...process.env, MATHUA_GRADE4_BROWSER: '1', CORS_ALLOWED_ORIGINS: baseURL },
      stdio: ['ignore', 'inherit', 'inherit'],
    })
    await expect.poll(() => {
      if (engine?.exitCode !== null) throw new Error('Child failed to start')
      try { backend = 'http://' + readFileSync(ready, 'utf8') } catch { return false }
      return /^http:\/\/127\.0\.0\.1:\d+$/.test(backend)
    }, { timeout: 22_000 }).toBe(true)
    starts++
  }

  async function open(name: Guest) {
    await ctx?.close()
    const account = (JSON.parse(readFileSync(join(dir!, 'guests.json'), 'utf8')) as Guests)[name]
    ctx = await chromium.launchPersistentContext(join(dir!, 'browser-' + name), {
      baseURL, channel: process.env.GRADE4_CHANNEL || undefined,
      headless: true, hasTouch: true, viewport: { width: 390, height: 844 },
      serviceWorkers: 'block',
      args: ['--disable-background-networking', '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1'],
    })
    ctx.setDefaultTimeout(12_000)
    await ctx.addInitScript(({ ID, Token }) => {
      localStorage.setItem('mathua_guest_id', ID)
      localStorage.setItem('mathua_guest_token', Token)
    }, account)
    // The port is new on every boot. Forward requests to the real child.
    // No data, response or grade is synthesized by this test.
    await ctx.route(api + '/**', async route => {
      const request = route.request()
      const url = backend + request.url().slice(api!.length)
      if (request.method() === 'POST' && url.endsWith('/api/quiz/answer') && dropReply) {
        dropReply = false
        const response = await route.fetch({ url, maxRetries: 0 })
        expect(response.status()).toBe(200)
        delivered++
        await route.abort('connectionreset')
        return
      }
      await route.continue({ url })
    })
    page = ctx.pages()[0] || await ctx.newPage()
    page.on('pageerror', error => errors.push(error.message))
    await page.goto(name === 'lesson' ? '/goals?quiz=1&lesson=lantern' : '/goals?quiz=1')
    await page.getByRole('button', { name: name === 'lesson' ? /Start check/ : /Start quiz/ }).tap()
  }

  const photo = async (name: string) => {
    expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
    await page.screenshot({ path: 'test-results/resume-' + name + '-390.png' })
  }
  const sync = async () => expect(page.getByText('Draft saved', { exact: true })).toBeVisible({ timeout: 8000 })
  const confirm = async () => page.getByRole('button', { name: /^Check answer$/i }).tap()
  const recover = async () => page.getByRole('button', { name: 'Check saved progress' }).tap()
  const field = () => page.locator('#quiz-answer')
  const clue = async () => page.getByRole('button', { name: /Show a clue/ }).tap()
  const lesson = () => page.getByRole('region', { name: 'Lantern check' })
  const answer = () => lesson().getByRole('textbox', { name: 'Answer', exact: true })
  const scratch = () => page.getByRole('textbox', { name: /Scratch work/ })
  try {
    await restart()
    await open('routine')
    await field().fill('12')
    await sync()
    await photo('routine-draft')
    await open('routine')
    await expect(field()).toHaveValue('12')
    await restart()
    await page.getByRole('button', { name: /^Scratch work/ }).tap()
    await scratch().fill('split each row')
    await clue()
    await expect(page.getByRole('img', { name: /6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds/ })).toBeVisible()
    await ctx!.close()
    await restart()
    await open('routine')
    await expect(field()).toHaveValue('12')
    await expect(scratch()).toHaveValue('split each row')
    await page.getByRole('button', { name: 'Hide scratch work' }).tap()
    await expect(page.getByRole('img', { name: /6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds/ })).toBeVisible()
    await photo('routine-clue')
    await field().fill('150')
    await confirm()
    await expect(page.getByText('Closed book')).toBeVisible()
    await restart()
    await open('routine')
    await clue()
    await expect(page.getByRole('img', { name: /6 rows of 27 lights. Each row has 20 blue circles and 7 amber diamonds/ })).toBeVisible()
    await restart()
    await field().fill('162')
    await confirm()
    const smaller = () => page.getByRole('img', { name: /3 rows of 12 lights. Each row has 10 blue circles and 2 amber diamonds/ })
    await expect(smaller()).toBeVisible()
    await open('routine')
    await expect(smaller()).toBeVisible()
    await photo('routine-model')
    await page.getByRole('button', { name: /Continue without scoring/ }).tap()
    await expect(page.getByText(/This was unscored/)).toBeVisible()

    await open('alone')
    await expect(field()).toHaveValue('')
    await field().fill('150')
    await sync()
    dropReply = true
    await confirm()
    await expect(page.getByRole('button', { name: 'Check saved progress' })).toBeVisible()
    await expect(page.getByRole('button', { name: /^Check answer$/i })).toBeDisabled()
    await expect(page.getByRole('button', { name: /Show a clue/ })).toBeDisabled()
    await photo('lost-reply')
    await restart()
    await recover()
    await expect(page.getByRole('link', { name: 'Back to Learn' })).toBeVisible()
    await expect(field()).toHaveCount(0)

    await open('lesson')
    await expect(answer()).toHaveValue('')
    await ctx!.setOffline(true)
    await answer().fill('81')
    await lesson().getByRole('button', { name: /^Scratch work/ }).tap()
    await scratch().fill('four rows')
    await expect(lesson().getByText(/waiting to sync|pending|offline/i)).toBeVisible()
    await photo('offline')
    await ctx!.close()
    await restart()
    await open('lesson')
    await expect(answer()).toHaveValue('81')
    await expect(scratch()).toHaveValue('four rows')
    await sync()
    await photo('reconnected')
    dropReply = true
    await confirm()
    await expect(page.getByRole('button', { name: 'Check saved progress' })).toBeVisible()
    await expect(lesson().getByRole('button', { name: /Check answer/i })).toBeDisabled()
    await expect(lesson().getByRole('button', { name: /Need a clue/ })).toBeDisabled()
    await restart()
    await recover()
    await expect(lesson().getByText(/now unscored practice/)).toBeVisible()
    await expect(answer()).toHaveValue('')
    await open('lesson')
    await expect(lesson().getByText(/now unscored practice/)).toBeVisible()
    await answer().fill('92')
    await confirm()
    const choice = () => lesson().getByRole('radio', { name: /(?=.*(?:5 × 20|20 × 5))(?=.*(?:5 × 6|6 × 5))/ })
    await choice().check()
    const labels = await lesson().getByRole('radio').evaluateAll(nodes => nodes.map(n => n.parentElement?.textContent))
    const tens = () => lesson().getByRole('textbox', { name: /5 × 20|20 × 5/ })
    const ones = () => lesson().getByRole('textbox', { name: /5 × 6|6 × 5/ })
    await tens().fill('10')
    await sync()
    await restart()
    await open('lesson')
    await expect(choice()).toBeChecked()
    expect(await lesson().getByRole('radio').evaluateAll(nodes => nodes.map(n => n.parentElement?.textContent))).toEqual(labels)
    await expect(tens()).toHaveValue('10')
    await expect(ones()).toHaveValue('')
    await photo('split')
    await lesson().getByRole('button', { name: /Need a clue/ }).tap()
    await expect(lesson().getByText(/now unscored practice/)).toBeVisible()
    await restart()
    await open('lesson')
    await expect(lesson().getByText(/now unscored practice/)).toBeVisible()
    await expect(tens()).toHaveValue('10')
    await tens().fill('100')
    await ones().fill('30')
    await confirm()
    const story = () => lesson().getByRole('textbox', { name: /muffins/ })
    await expect(story()).toHaveValue('')
    await restart()
    await open('lesson')
    await story().fill('154')
    await sync()
    await confirm()
    await expect(lesson().getByRole('heading', { name: 'Check complete' })).toBeVisible()
    await photo('done')
    expect(delivered).toBe(2)
    expect(errors).toEqual([])
    console.log('Verified process starts', starts, 'and discarded committed replies', delivered)
  } finally {
    await ctx?.close()
    await stop()
  }
})
