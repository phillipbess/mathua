import { expect, test, type Page } from '@playwright/test'

async function openProduct(page: Page, profile: 'STRETCH' | 'PEER') {
  const id = process.env[`GRADE4_${profile}_ID`]
  const token = process.env[`GRADE4_${profile}_TOKEN`]
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })
  await page.goto('/goals?quiz=1')
  await page.getByRole('button', { name: /Start quiz/ }).tap()
  await expect(page.getByText('Closed book')).toBeVisible()
  await expect(page.getByText(/25\s*×\s*6/).first()).toBeVisible()
}

test.afterEach(async ({ page }) => {
  expect((await page.pageErrors()).map(e => e.message)).toEqual([])
})

test('a clue keeps the same demand and a fresh answer earns one result', async ({ page }) => {
  await openProduct(page, 'PEER')
  const check = page.getByRole('button', { name: /Check Answer/i })
  await page.getByRole('button', { name: /Show a clue/ }).tap()
  await expect(page.getByRole('img', { name: /6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds/ })).toBeVisible()
  await page.locator('#quiz-answer').fill('150')
  await check.tap()
  await expect(page.getByText('Closed book')).toBeVisible()
  await expect(page.getByText(/27\s*×\s*6/).first()).toBeVisible()
  await expect(page.getByText('No answers scored yet')).toBeVisible()
  await expect(page.locator('#quiz-answer')).toHaveValue('')
  await page.screenshot({ path: 'test-results/progression-peer-390.png' })
  await page.locator('#quiz-answer').fill('162')
  await check.tap()
  const cont = page.getByRole('button', { name: /^Continue/ })
  await expect(cont).toBeVisible()
  await cont.tap()
  await expect(page.getByText(/Quiz complete/i).first()).toBeVisible()
})

test('the same answer alone can lead to one new tens demand', async ({ page }) => {
  await openProduct(page, 'STRETCH')
  const started = Date.now()
  await page.screenshot({ path: 'test-results/progression-independent-390.png' })
  await page.locator('#quiz-answer').fill('150')
  // Exercise the ordinary, untimed solving path in real wall-clock time.
  // A faster correct answer can move the native scheduler to a new concept.
  await expect.poll(() => Date.now() - started, { timeout: 23_000 }).toBeGreaterThan(17_000)
  await page.getByRole('button', { name: /Check Answer/i }).tap()
  const cont = page.getByRole('button', { name: /^Continue/ })
  await expect(cont).toBeVisible()
  await cont.tap()
  const next = page.getByRole('link', { name: 'Try the next wall' })
  await expect(next).toBeVisible()
  await page.screenshot({ path: 'test-results/progression-next-390.png' })
  await next.tap()
  const card = page.getByRole('region', { name: 'Lantern Observatory' })
  const prompt = card.getByText('6 rows of 42 lights. How many lights altogether?')
  await expect(prompt).toBeVisible()
  await expect(card.getByText('Practice · Unscored', { exact: true })).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  await expect(card.getByText(/252|240|tens and ones|split 42|40 and 2/)).toHaveCount(0)
  const total = card.getByRole('textbox', { name: 'Total lights' })
  await expect(total).toHaveValue('')
  await page.screenshot({ path: 'test-results/progression-stretch-390.png' })
  await total.fill('25')
  await page.reload()
  await expect(prompt).toBeVisible()
  await expect(total).toHaveValue('25')
  await total.fill('252')
  await card.getByRole('button', { name: 'Check answer' }).tap()
  await expect(card.getByText(/252 lights.*practice/)).toBeVisible()
  await page.screenshot({ path: 'test-results/progression-done-390.png' })
  const decision = page.waitForResponse(r => new URL(r.url()).pathname === '/api/next'
    && r.request().method() === 'GET' && r.ok())
  await card.getByRole('link', { name: 'Continue learning' }).tap()
  const { primary } = await (await decision).json()
  expect(primary.conceptId).not.toBe('arith.mult.double')
  const head = page.getByRole('region', { name: 'Next up' }).getByRole('link').first()
  await expect(head).toHaveAttribute('href', primary.action.href)
  await page.screenshot({ path: 'test-results/progression-after-390.png' })
})
