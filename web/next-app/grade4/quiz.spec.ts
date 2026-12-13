import { expect, test } from '@playwright/test'

test.afterEach(async ({ page }) => {
  expect((await page.pageErrors()).map(error => error.message)).toEqual([])
})

test('a clue changes the pending quiz question into unscored practice', async ({ page }) => {
  const id = process.env.GRADE4_TEMP_ID
  const token = process.env.GRADE4_TEMP_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })
  const start = async () => {
    await page.goto('/goals?quiz=1')
    await page.getByRole('button', { name: /Start quiz/ }).tap()
  }
  const clue = page.getByRole('button', { name: /Show a clue/ })
  const check = page.getByRole('button', { name: /Check Answer/i })
  const answer = async (value: string) => {
    await page.locator('#quiz-answer, math-field').first().tap()
    await page.keyboard.type(value)
    await check.tap()
  }
  await start()
  await clue.tap()
  const wall = page.getByRole('img', { name: /6 rows with 20 blue lights and 5 amber/ })
  await expect(wall.locator('circle')).toHaveCount(150)
  await expect(wall.locator('circle[fill="#ffce70"]')).toHaveCount(30)
  await expect(page.getByText('Closed book')).toHaveCount(0)
  await page.screenshot({ path: 'test-results/lantern.png' })
  await start()
  await expect(wall).toBeVisible()
  await answer('150')
  await expect(page.getByText('Closed book')).toBeVisible()
  await expect(page.getByText('No answers scored yet')).toBeVisible()
  await start()
  await clue.tap()
  await expect(page.getByRole('img', { name: /6 rows with 20 blue lights and 7 amber/ }).locator('circle')).toHaveCount(162)
  await answer('162')
  await expect(page.getByRole('img', { name: /3 rows with 10 blue lights and 2 amber/ }).locator('circle')).toHaveCount(36)
  await page.getByRole('button', { name: /Continue without scoring/ }).tap()
  await expect(page.getByText(/This was unscored/)).toBeVisible()
})


test('the same total without a clue earns one independent quiz result', async ({ page }) => {
  const id = process.env.GRADE4_INDEPENDENT_ID
  const token = process.env.GRADE4_INDEPENDENT_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })
  await page.goto('/goals?quiz=1')
  await page.getByRole('button', { name: /Start quiz/ }).tap()
  await expect(page.getByText('Closed book')).toBeVisible()
  await page.locator('#quiz-answer').fill('150')
  await page.getByRole('button', { name: /Check Answer/i }).tap()
  await expect(page.getByText('1/1 correct')).toBeVisible()
  await expect(page.getByRole('link', { name: /Keep learning/ })).toBeVisible()
})

test('Learn models, guides and removes the split without awarding credit', async ({ page }) => {
  const id = process.env.GRADE4_LEARN_ID
  const token = process.env.GRADE4_LEARN_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })
  await page.goto('/learn?concept=arith.mult.double')
  const card = page.getByRole('region', { name: 'Lantern Observatory' })
  const tap = (name: string) => card.getByRole('button', { name }).tap({ timeout: 10000 })
  const answer = async (value: string) => {
    await card.getByRole('textbox').fill(value)
    await tap('Check answer')
  }
  await tap('Split each row')
  await expect(card.getByText('6 × 20 = 120')).toBeVisible()
  await tap('Light the last 3 columns')
  await expect(card.getByText('6 × 3 = 18')).toBeVisible()
  await tap('Add the groups')
  await expect(card.getByText('6 × 23 = 120 + 18 = 138')).toBeVisible()
  await expect(card.getByRole('img').locator('circle')).toHaveCount(120)
  await expect(card.getByRole('img').locator('path')).toHaveCount(18)
  await card.screenshot({ path: 'test-results/observatory.png' })
  await tap('Try a new wall')
  await answer('144')
  await expect(card.getByText(/Count just the diamonds/)).toBeVisible()
  await answer('24')
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()
  await page.reload()
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()
  await answer('144')
  await expect(card.getByText(/6 rows of 26 lights/)).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  await answer('156')
  await expect(card.getByText(/156 lights/)).toBeVisible()
  await page.reload()
  await expect(card.getByText(/156 lights/)).toBeVisible()
})

for (const scenario of ['REPAIR', 'UNKNOWN']) {
  test(`Learn checks only the missing prerequisite for ${scenario}`, async ({ page }) => {
    const id = process.env[`GRADE4_${scenario}_ID`]
    const token = process.env[`GRADE4_${scenario}_TOKEN`]
    if (!id || !token) throw new Error('Run through TestGrade4Browser')
    await page.addInitScript(({ id, token }) => {
      localStorage.setItem('mathua_guest_id', id)
      localStorage.setItem('mathua_guest_token', token)
    }, { id, token })
    await page.goto('/learn?concept=arith.mult.double')
    const card = page.getByRole('region', { name: 'Lantern Observatory' })
    const tap = (name: string) => card.getByRole('button', { name }).tap({ timeout: 10000 })
    const answer = async (value: string) => {
      await card.getByRole('textbox').fill(value)
      await tap('Check answer')
    }
    if (scenario === 'UNKNOWN') {
      await expect(card.getByText(/3 rows each have 4 lights/)).toBeVisible()
      await answer('12')
      await expect(card.getByText(/6 rows each have 2 lights/)).toBeVisible()
      await answer('8')
      await expect(card.getByRole('img').locator('circle')).toHaveCount(12)
      await tap('Try a fresh question')
      await expect(card.getByText(/12 lights are arranged/)).toBeVisible()
      await expect(card.getByRole('img')).toHaveCount(0)
      await answer('2')
      await expect(card.getByText(/6 rows each have 3 lights/)).toBeVisible()
      return
    }
    await expect(card.getByText('What does the 12 count?')).toBeVisible()
    await tap('Individual lights')
    await expect(card.getByText(/12 tens = 120 lights/)).toBeVisible()
    await page.reload()
    const wall = card.getByRole('img')
    await expect(wall.locator('rect')).toHaveCount(12)
    await expect(wall.locator('circle')).toHaveCount(120)
    await card.screenshot({ path: 'test-results/repair.png' })
    await tap('Try a fresh question')
    await expect(card.getByText(/Four rows each have 20 lights/)).toBeVisible()
    await expect(wall).toHaveCount(0)
    await expect(card.getByRole('textbox', { name: 'Lights' })).toBeVisible()
    await answer('80')
    await expect(card.getByRole('button', { name: 'Split each row' })).toBeVisible()
  })
}
