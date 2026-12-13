import { readFile } from 'node:fs/promises'
import { expect, test, type Page } from '@playwright/test'

async function learner(page: Page, tag: string) {
  const id = process.env['GRADE4_' + tag + '_ID']
  const token = process.env['GRADE4_' + tag + '_TOKEN']
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token, parent }) => {
    if (parent) {
      localStorage.setItem('mathua_token', token)
      localStorage.setItem('mathua_user', JSON.stringify({ id, role: 'owner', name: 'Sample PARENT' }))
    } else {
      localStorage.setItem('mathua_guest_id', id)
      localStorage.setItem('mathua_guest_token', token)
    }
  }, { id, token, parent: tag === 'PARENT' })
}

test.afterEach(async ({ page }) => {
  expect((await page.pageErrors()).map(err => err.message)).toEqual([])
})

test('a mixed check keeps the first miss and asks one fresh calculation', async ({ page }) => {
  await learner(page, 'MIXED')
  await page.goto('/goals?quiz=1')
  await page.getByRole('button', { name: /Start quiz/ }).tap()
  const card = page.getByRole('region', { name: 'Lantern check' })
  const submit = card.getByRole('button', { name: 'Check answer' })
  const field = card.getByRole('textbox')
  for (let position = 1; position <= 4; position++) {
    await expect(card.getByText('Mixed check')).toBeVisible()
    await expect(card.getByText('Independent check · ' + position + ' of 4')).toBeVisible()
    const heading = card.getByRole('heading')
    await expect(heading).toBeVisible()
    const prompt = await heading.innerText()
    await page.screenshot({ path: 'test-results/review-mixed-' + position + '.png' })
    if (prompt === '3 × 28 = ?') {
      await field.fill('1')
      await submit.tap()
      await expect(card.getByText(/now unscored practice/)).toBeVisible()
      await page.screenshot({ path: 'test-results/review-mixed-retry.png' })
      await field.fill('84')
    } else if (prompt === '8 × 20 = ?') {
      await field.fill('160')
    } else if (prompt.includes('7 shelves')) {
      await card.getByRole('textbox', { name: 'Count (books)' }).fill('161')
    } else {
      expect(prompt).toContain('5 rows of 27 lights')
      const opt = card.getByRole('radio', { name: /(?=.*(?:5 × 20|20 × 5))(?=.*(?:5 × 7|7 × 5))/ })
      await opt.check()
      await card.getByRole('textbox', { name: /5 × 20|20 × 5/ }).fill('100')
      await card.getByRole('textbox', { name: /5 × 7|7 × 5/ }).fill('35')
    }
    await submit.tap()
  }
  await card.getByRole('link', { name: 'Try one fresh question' }).tap()
  const intro = page.getByRole('button', { name: /Start check|Start lesson check|Begin check/ })
  await expect(intro.or(card.getByText('3 × 29 = ?'))).toBeVisible()
  if (await intro.isVisible()) await intro.tap()
  await expect(card.getByText('3 × 29 = ?')).toBeVisible()
  await expect(card.getByText(/1 of 1/)).toBeVisible()
  await field.fill('87')
  await submit.tap()
  await expect(card.getByRole('heading', { name: 'Check complete' })).toBeVisible()
})

for (const tag of ['EARLY', 'WEEK', 'MISS']) {
  test('a scheduled review uses the saved independent question for ' + tag, async ({ page }) => {
    await learner(page, tag)
    const open = async () => {
      await page.goto('/review')
      await page.getByRole('button', { name: /Start review/ }).tap()
      await expect(page.getByText('Independent check', { exact: true })).toBeVisible()
      await expect(page.getByText(/27\s*×\s*6/).first()).toBeVisible()
      await expect(page.getByText(/162|Multiply two-digit numbers/)).toHaveCount(0)
    }
    await open()
    if (tag === 'WEEK') await open()
    await expect(page.getByText('Enter one whole number.', { exact: true })).toBeVisible()
    await expect(page.locator('input#review-answer')).toHaveAttribute('inputmode', 'numeric')
    await expect(page.locator('math-field')).toHaveCount(0)
    await expect(page.getByText(/XP like practice|fraction/i)).toHaveCount(0)
    await page.screenshot({ path: 'test-results/review-due-' + tag + '.png' })
    await page.locator('#review-answer').fill(tag === 'MISS' ? '127' : '162')
    await page.getByRole('button', { name: /Check Answer/i }).tap()
    if (tag === 'MISS') {
      await page.getByRole('button', { name: /^Next\s*→/ }).tap()
      await expect(page.getByText(/28\s*×\s*6/).first()).toBeVisible()
      await expect(page.locator('#review-answer')).toHaveValue('')
      await page.locator('#review-answer').fill('128')
      await page.getByRole('button', { name: /Check Answer/i }).tap()
      for (const line of ['28 = 20 + 8', '6 × 20 = 120', '6 × 8 = 48', '120 + 48 = 168']) {
        await expect(page.getByText(line, { exact: false }).first()).toBeVisible()
      }
      await expect(page.getByRole('button', { name: 'Read aloud', exact: true })).toBeVisible()
      await page.screenshot({ path: 'test-results/review-worked-' + tag + '.png' })
      await page.getByRole('button', { name: 'Continue', exact: true }).tap()
    } else {
      await page.getByRole('button', { name: 'Continue', exact: true }).tap()
      await expect(page.getByText('Check complete', { exact: true })).toBeVisible()
      await expect(page.getByText('You solved this fresh question on your own.')).toBeVisible()
      await expect(page.getByRole('button', { name: /Review again/ })).toHaveCount(0)
      await expect(page.getByRole('link', { name: 'Continue learning' })).toHaveAttribute('href', '/learn')
    }
    await page.screenshot({ path: 'test-results/review-result-' + tag + '.png' })
  })
}

test('parent note distinguishes a retry, a recent success, week-old evidence and a miss', async ({ page }) => {
  await learner(page, 'PARENT')
  const targets: string[] = []
  page.on('request', r => targets.push(r.url()))
  await page.goto('/admin/users')
  for (const [tag, text] of [['MIXED', 'Retry after first try · 84'], ['EARLY', 'Early check only'], ['WEEK', 'Retained on delayed check'], ['MISS', 'Needs follow-up check']]) {
    const row = page.getByRole('row').filter({ hasText: 'Sample ' + tag })
    await row.getByRole('button', { name: 'View lesson progress' }).click()
    const note = row.getByRole('region', { name: 'Lantern lesson progress' })
    await expect(note.getByText('This week', { exact: true })).toBeVisible()
    await expect(note).toContainText(text)
    if (tag === 'MIXED') {
      await expect(note).toContainText('A delayed retention check is still pending.')
      await expect(note).toContainText('First response · 87')
    } else if (tag === 'MISS') {
      await expect(note).toContainText('What is 28 × 6?')
      await expect(note).toContainText('First response · 128')
    } else {
      await expect(note).toContainText('What is 27 × 6?')
    }
    await note.scrollIntoViewIfNeeded()
    expect(await note.evaluate(el => el.scrollWidth - el.clientWidth)).toBeLessThanOrEqual(1)
    await note.screenshot({ path: 'test-results/review-parent-' + tag + '.png' })
    if (tag === 'WEEK') {
      const date = new Date(Date.now() + 4 * 86400000).toISOString().slice(0, 10)
      const until = note.getByLabel('Pause until (UTC date)')
      await until.fill(date)
      await note.getByRole('button', { name: 'Pause lessons' }).click()
      await expect(note.getByText('Paused until · ' + date + ' (UTC)')).toBeVisible()
      await expect(note.getByText(/Next:.*paused/i)).toBeVisible()
      const save = page.waitForEvent('download')
      await note.getByRole('button', { name: 'Export record' }).click()
      const download = await save
      expect(download.suggestedFilename()).toBe('math-progress.json')
      const text = await readFile(await download.path(), 'utf8')
      expect(JSON.parse(text)).toMatchObject({ controls: { paused_until: date }, weekly: { retention: { state: 'retained', latest: { first: '162' } } } })
      expect(text).not.toMatch(/password|student_id|expected|token|session_id/i)
      expect(text).not.toContain(process.env.GRADE4_WEEK_ID!)
      await download.delete()
      await note.getByRole('button', { name: 'Resume lessons' }).click()
      await expect(note.getByRole('button', { name: 'Resume lessons' })).toHaveCount(0)
      await expect(note.getByText(/Next:.*paused/i)).toHaveCount(0)
    }
    await row.getByRole('button', { name: 'Hide lesson progress' }).click()
    await expect(note).toHaveCount(0)
    const id = process.env['GRADE4_' + tag + '_ID']!
    expect(targets.some(url => url.includes(id))).toBe(false)
  }
})

for (const tag of ['FLAG', 'BROKEN', 'ISSUE']) {
  test('reporting a live question leaves it unscored for ' + tag, async ({ page }) => {
    await learner(page, tag)
    const review = tag === 'FLAG'
    await page.goto(review ? '/review' : '/goals?quiz=1')
    await page.getByRole('button', { name: review ? /Start review/ : /Start quiz/ }).tap()
    await page.getByRole('button', { name: /Report a problem/i }).tap()
    const dialog = page.getByRole('dialog', { name: 'Report a problem' })
    await expect(dialog).toBeVisible()
    await dialog.getByRole('combobox').selectOption('formatting')
    await dialog.getByRole('button', { name: 'Send report' }).tap()
    await expect(page.getByText('Question reported. This question was not scored.')).toBeVisible()
    await expect(page.getByRole('link', { name: 'Back to Learn', exact: true })).toHaveAttribute('href', '/learn')
    await expect(page.getByRole('button', { name: /Check answer/i })).toHaveCount(0)
    await page.screenshot({ path: 'test-results/review-reported-' + tag + '.png' })
  })
}

test('a due skill without a new supported question stays due', async ({ page }) => {
  await learner(page, 'EMPTY')
  await page.goto('/review')
  await page.getByRole('button', { name: /Start review/ }).tap()
  await expect(page.getByRole('heading', { name: 'A good place to pause' })).toBeVisible()
  await expect(page.getByText(/We need a fresh question/)).toBeVisible()
  await expect(page.getByText(/All caught up|Nothing is due/)).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Back to Learn', exact: true })).toHaveAttribute('href', '/learn')
  await page.screenshot({ path: 'test-results/review-no-fresh.png' })
})
