import { test, expect, type Page, type Locator } from '@playwright/test'

async function enter(page: Page, learner: 'CHECK' | 'HELP') {
  const id = process.env['GRADE4_' + learner + '_ID']
  const token = process.env['GRADE4_' + learner + '_TOKEN']
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })
  await page.goto('/learn?concept=arith.mult.double')
  const lesson = page.getByRole('region', { name: 'Lantern Observatory' })
  await lesson.getByRole('link', { name: 'Take lesson check' }).click()
  const check = page.getByRole('region', { name: 'Lantern check' })
  await expect(check.getByRole('heading', { name: 'Check what you know' })).toBeVisible()
  await check.getByRole('button', { name: 'Start check' }).click()
  await expect(check.getByText('4 × 23 = ?')).toBeVisible()
  return check
}

async function capture(page: Page, name: string) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
  await page.screenshot({ path: 'test-results/assessment-' + name + '.png' })
}

// Solve from the actual display without consulting a private key or an ID.
async function chooseSplit(check: Locator) {
  const options = check.getByRole('radio')
  await expect(options).toHaveCount(4)
  for (const option of await options.all()) {
    await expect(option).not.toBeChecked()
  }
  const match = options.filter({ visible: true })
  const byName = check.getByRole('radio', { name: /(?=.*(?:5 × 20|20 × 5))(?=.*(?:5 × 6|6 × 5))/ })
  await expect(match).toHaveCount(4)
  await byName.check()
  await expect(check.getByRole('textbox')).toHaveCount(2)
}

test('placed zero-XP learner opens a lesson check and answers all three dimensions at 390 px', async ({ page }) => {
  const check = await enter(page, 'CHECK')
  const field = check.getByRole('textbox')
  const submit = check.getByRole('button', { name: 'Check answer' })
  await expect(field).toHaveValue('')
  await capture(page, 'calculation-390')
  await field.fill('4×23')
  await submit.tap()
  await expect(check.getByText('Enter one whole number.')).toBeVisible()
  await expect(field).toHaveValue('4×23')
  await field.fill('92')
  await submit.tap()
  await expect(check.getByText(/Which expression counts all/)).toBeVisible()
  await expect(check.getByRole('textbox')).toHaveCount(0)
  await capture(page, 'reasoning-390')
  await chooseSplit(check)
  const hundreds = check.getByRole('textbox', { name: /5 × 20|20 × 5/ })
  const ones = check.getByRole('textbox', { name: /5 × 6|6 × 5/ })
  await expect(hundreds).toHaveValue('')
  await expect(ones).toHaveValue('')
  for (const control of [hundreds, ones, submit]) {
    const geometry = await control.evaluate(el => {
      const r = el.getBoundingClientRect()
      const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)
      return {
        visible: r.top >= 0 && r.bottom <= window.innerHeight - 68,
        tappable: hit === el || el.contains(hit),
        height: r.height,
      }
    })
    expect(geometry.visible).toBe(true)
    expect(geometry.tappable).toBe(true)
    expect(geometry.height).toBeGreaterThanOrEqual(44)
  }
  await capture(page, 'split-390')
  await hundreds.fill('100')
  await expect(submit).toBeDisabled()
  await ones.fill('30')
  await submit.tap()
  await expect(check.getByText(/Each of 7 trays holds 22 muffins/)).toBeVisible()
  await expect(field).toHaveValue('')
  expect(await check.ariaSnapshot()).not.toMatch(/multipli|times|×|trays of 20|154/i)
  await capture(page, 'story-390')
  await field.fill('154')
  await submit.tap()
  await expect(check.getByRole('heading', { name: 'Check complete' })).toBeVisible()
  await capture(page, 'complete-390')
  await check.getByRole('link', { name: 'Back to Learn' }).tap()
  await expect(page.getByRole('region', { name: 'Next up' })).toBeVisible()
})

test('desktop keyboard preserves a miss and a partial split when requesting help', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  const check = await enter(page, 'HELP')
  const field = check.getByRole('textbox')
  await field.fill('81')
  await field.press('Enter')
  await expect(check.getByText('This question is now unscored practice.')).toBeVisible()
  await expect(field).toHaveValue('')
  await field.fill('92')
  await field.press('Enter')
  await chooseSplit(check)
  await field.first().fill('1')
  await check.getByRole('button', { name: /Need a clue/ }).click()
  await expect(check.getByText('This question is now unscored practice.')).toBeVisible()
  await expect(field.first()).toHaveValue('1')
  await expect(field.last()).toHaveValue('')
  await capture(page, 'clue-1280')
})
