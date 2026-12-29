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
  const wall = page.getByRole('img', { name: /6 rows of 25 lights. Each row has 20 blue circles and 5 amber diamonds/ })
  await expect(wall.locator('circle')).toHaveCount(120)
  await expect(wall.locator('path')).toHaveCount(30)
  await expect(page.getByText('Closed book')).toHaveCount(0)
  await page.screenshot({ path: 'test-results/lantern.png' })
  await start()
  await expect(wall).toBeVisible()
  await answer('150')
  await expect(page.getByText('Closed book')).toBeVisible()
  await expect(page.getByText('No answers scored yet')).toBeVisible()
  await start()
  await clue.tap()
  await expect(page.getByRole('img', { name: /6 rows of 27 lights. Each row has 20 blue circles and 7 amber diamonds/ }).locator('circle')).toHaveCount(120)
  await expect(page.getByRole('img', { name: /6 rows of 27 lights. Each row has 20 blue circles and 7 amber diamonds/ }).locator('path')).toHaveCount(42)
  await answer('162')
  await expect(page.getByRole('img', { name: /3 rows of 12 lights. Each row has 10 blue circles and 2 amber diamonds/ }).locator('circle')).toHaveCount(30)
  await expect(page.getByRole('img', { name: /3 rows of 12 lights. Each row has 10 blue circles and 2 amber diamonds/ }).locator('path')).toHaveCount(6)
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
  await page.locator('#quiz-answer').fill('25×6')
  await page.getByRole('button', { name: /Check Answer/i }).tap()
  await expect(page.getByText('Enter one whole number.')).toBeVisible()
  await expect(page.locator('#quiz-answer')).toHaveValue('25×6')
  await page.locator('#quiz-answer').fill('150')
  const graded = page.waitForResponse(r => r.url().endsWith('/api/quiz/answer') && r.request().method() === 'POST' && r.ok())
  await page.getByRole('button', { name: /Check Answer/i }).tap()
  const verdict = await (await graded).json()
  expect(verdict.correct).toBe(true)
  expect(verdict.done).toBe(true)
  const cont = page.getByRole('button', { name: /^Continue/ })
  await expect(cont).toBeVisible()
  await cont.tap()
  await expect(page.getByRole('heading', { name: 'Check complete' })).toBeVisible()
  await expect(page.getByText('Your answers are saved.')).toBeVisible()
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
    await card.getByRole('textbox').first().fill(value)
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

test('Learn 6 x 23 practice wall repairs 123 across reload without scoring', async ({ page }) => {
  const id = process.env.GRADE4_WALL23_ID
  const token = process.env.GRADE4_WALL23_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })

  const assertNoOverflow = async () => {
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
    expect(overflow).toBe(false)
  }

  await page.goto('/learn?concept=arith.mult.double&wall=1')
  const card = page.getByRole('region', { name: 'Lantern Observatory' })
  const tap = (name: string) => card.getByRole('button', { name }).tap({ timeout: 10000 })
  const answer = async (label: string, value: string) => {
    await card.getByRole('textbox', { name: label }).fill(value)
    await tap('Check answer')
  }

  await expect(card.getByRole('heading', { name: 'Count the wall' })).toBeVisible()
  const wall = card.getByRole('img', { name: /6 rows of 23 lights/ })
  await expect(wall.locator('circle')).toHaveCount(120)
  await expect(wall.locator('path')).toHaveCount(18)
  await expect(card.getByText('20 blue circles per row')).toBeVisible()
  await expect(card.getByText('3 amber diamonds per row')).toBeVisible()
  await expect(card.getByText(/138/)).toHaveCount(0)
  await assertNoOverflow()

  await answer('Total lights', '123')
  await expect(card.getByRole('heading', { name: 'What does the 3 count?' })).toBeVisible()
  await expect(card.getByText(/You entered 123\./)).toBeVisible()
  await tap('3 amber lights on the whole wall')
  await expect(card.getByRole('heading', { name: 'What does the 3 count?' })).toBeVisible()
  await expect(card.getByText(/3 cannot be all the amber lights on the whole wall/)).toBeVisible()
  await assertNoOverflow()
  for (const choiceLabel of [
    '3 columns of amber diamonds',
    '3 amber lights in each row',
    '3 amber lights on the whole wall',
  ]) {
    const button = card.getByRole('button', { name: choiceLabel })
    await button.scrollIntoViewIfNeeded()
    const check = await button.evaluate((el) => {
      const rect = el.getBoundingClientRect()
      const cx = rect.left + rect.width / 2
      const cy = rect.top + rect.height / 2
      const hit = document.elementFromPoint(cx, cy)
      const hitInside = !!hit && (hit === el || el.contains(hit))
      const primaryNav = document.querySelector('nav[aria-label="Primary"]')
      const bottomNavTop = primaryNav ? primaryNav.getBoundingClientRect().top : window.innerHeight
      return {
        hitInside,
        hitDesc: hit ? `${hit.tagName.toLowerCase()}.${hit.className}` : 'null',
        buttonBottom: Math.round(rect.bottom),
        bottomNavTop: Math.round(bottomNavTop),
        clearsBottomNav: rect.bottom <= bottomNavTop,
      }
    })
    console.log(`wall23-meaning choice "${choiceLabel}":`, JSON.stringify(check))
    expect(check.hitInside, `choice "${choiceLabel}" hit ${check.hitDesc}`).toBe(true)
    expect(check.clearsBottomNav, `choice "${choiceLabel}" bottom ${check.buttonBottom} vs nav top ${check.bottomNavTop}`).toBe(true)
  }
  await card.screenshot({ path: 'test-results/repair-123-meaning.png' })

  await page.reload()
  await expect(card.getByRole('heading', { name: 'What does the 3 count?' })).toBeVisible()
  await expect(card.getByText(/You entered 123\./)).toBeVisible()

  await tap('3 amber lights in each row')
  await expect(card.getByRole('heading', { name: 'Count the amber lights' })).toBeVisible()
  await expect(card.getByRole('textbox', { name: 'Amber lights' })).toBeVisible()
  await assertNoOverflow()
  await card.screenshot({ path: 'test-results/repair-123-amber.png' })

  await answer('Amber lights', '138')
  await expect(card.getByRole('heading', { name: 'Count the amber lights' })).toBeVisible()
  await expect(card.getByText(/138 is the whole wall/)).toBeVisible()

  await page.reload()
  await expect(card.getByRole('heading', { name: 'Count the amber lights' })).toBeVisible()

  await answer('Amber lights', '18')
  await expect(card.getByRole('heading', { name: 'Now find the whole wall' })).toBeVisible()
  await expect(card.getByText('120 blue + 18 amber')).toBeVisible()

  await answer('Total lights', '18')
  await expect(card.getByRole('heading', { name: 'Now find the whole wall' })).toBeVisible()
  await expect(card.getByText(/18 is just the amber lights/)).toBeVisible()

  await page.reload()
  await expect(card.getByRole('heading', { name: 'Now find the whole wall' })).toBeVisible()
  await expect(card.getByText('120 blue + 18 amber')).toBeVisible()

  await answer('Total lights', '138')
  await expect(card.getByRole('heading', { name: 'The wall is lit' })).toBeVisible()
  await expect(card.getByText('6 × 23 = 120 + 18 = 138', { exact: true })).toBeVisible()
  await expect(card.getByText(/guided practice \(unscored\)/)).toBeVisible()
  const continueLink = card.getByRole('link', { name: 'Continue learning' })
  await expect(continueLink).toBeVisible()
  await assertNoOverflow()

  const decision = page.waitForResponse(r => new URL(r.url()).pathname === '/api/next'
    && r.request().method() === 'GET' && r.ok())
  await continueLink.tap()
  const { primary, alternatives } = await (await decision).json()
  await expect(page).toHaveURL(/\/learn(?:\?.*)?$/)
  await expect(page.getByText('Could not load what to study next.')).toHaveCount(0)
  const nextUp = page.getByRole('region', { name: 'Next up' })
  await expect(nextUp).toBeVisible({ timeout: 10000 })
  const primaryRecLink = nextUp.getByRole('link').first()
  await expect(primaryRecLink).toBeVisible({ timeout: 10000 })
  const primaryHref = await primaryRecLink.getAttribute('href')
  const nextUpText = (await nextUp.innerText()).replace(/\s+/g, ' ').trim()
  console.log(`wall23-done Continue learning -> /learn primaryHref=${primaryHref} text=${nextUpText}`)
  await assertNoOverflow()
  await page.screenshot({ path: 'test-results/repair-123-next.png' })

  // This fixture has no placement. The family home must keep the actual
  // diagnostic first (with autostart) and avoid turning the alternatives into a subject menu.
  expect(primary.action.href).toBe('/onboard')
  expect(primaryHref).toBe('/onboard?autostart=1')
  await expect(nextUp.getByRole('link')).toHaveCount(1)
  // Separately reopen the same native practice route to verify reentry.
  const practice = alternatives.find((r: { conceptId: string }) => r.conceptId === 'arith.mult.double')
  expect(practice?.action.href).toBe('/learn?concept=arith.mult.double')
  await page.goto(practice.action.href)

  await expect(card).toBeVisible({ timeout: 10000 })
  await expect(card.getByRole('heading', { name: 'Let’s try 6 rows of 24' })).toBeVisible()
  await expect(card.getByText('How many amber lights are in all six rows?')).toBeVisible()
  await expect(card.getByRole('heading', { name: 'The wall is lit' })).toHaveCount(0)
  await expect(card.getByRole('button', { name: 'Split each row' })).toHaveCount(0)
  await assertNoOverflow()
  await card.screenshot({ path: 'test-results/repair-123-reentry.png' })

  await answer('Amber lights', '24')
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()
  await expect(card.getByRole('textbox', { name: 'Total lights' })).toBeVisible()

  await page.reload()
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()
  await expect(card.getByRole('textbox', { name: 'Total lights' })).toBeVisible()

  await page.goto('/learn?concept=arith.mult.double&wall=1')
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()
  await expect(card.getByRole('heading', { name: 'Count the wall' })).toHaveCount(0)
  await assertNoOverflow()
})

test('Transfer mobile (390x844 touch): count validation, draft/hint/method reopen and multi-task progression', async ({ page }) => {
  const id = process.env.GRADE4_TRANSFER_ID
  const token = process.env.GRADE4_TRANSFER_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })

  const assertNoOverflow = async () => {
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
    expect(overflow).toBe(false)
  }

  await page.goto('/learn?concept=arith.mult.double')
  const card = page.getByRole('region', { name: 'Lantern Observatory' })
  const tap = (name: string) => card.getByRole('button', { name }).tap({ timeout: 10000 })

  await tap('Split each row')
  await tap('Light the last 3 columns')
  await tap('Add the groups')
  await tap('Try a new wall')

  await expect(card.getByText('20 blue circles per row')).toBeVisible()
  await expect(card.getByText('4 amber diamonds per row')).toBeVisible()

  const amberInput = card.getByRole('textbox', { name: 'Amber lights' })
  await amberInput.fill('6*4')
  await tap('Check answer')
  await expect(card.getByText('Enter one whole number.')).toBeVisible()
  await expect(amberInput).toHaveValue('6*4')
  await expect(card.getByText(/Count just the diamonds/)).toHaveCount(0)

  await amberInput.fill('24')
  await tap('Check answer')
  await expect(card.getByText('120 blue + 24 amber')).toBeVisible()

  await card.getByRole('textbox', { name: 'Total lights' }).fill('144')
  await tap('Check answer')

  await expect(card.getByText('6 rows of 26 lights. How many lights altogether?')).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  await expect(card.getByText(/120 blue/)).toHaveCount(0)
  await expect(card.getByText(/break 26 into 20 and 6/)).toHaveCount(0)
  const indInput = card.getByRole('textbox', { name: 'Total lights' })
  const methodInput = card.getByRole('textbox', { name: 'How did you work it out? (optional)' })
  await expect(methodInput).toBeVisible()

  await expect(indInput).toHaveValue('')
  await expect(methodInput).toHaveValue('')
  await page.screenshot({ path: 'test-results/transfer-blank-390.png' })
  await indInput.fill('15')
  // A reload with focus still in the input must not depend on a blur.
  await page.reload()
  await expect(indInput).toHaveValue('15')
  await methodInput.fill('6 twenties plus 6 sixes')
  await Promise.all([
    page.waitForResponse((res) => res.url().includes('/api/study/lantern') && res.request().method() === 'POST' && res.status() === 200),
    methodInput.blur(),
  ])
  await assertNoOverflow()
  await page.screenshot({ path: 'test-results/transfer-before-help-390.png' })

  await tap('Need a hint?')
  await expect(card.getByText(/break 26 into 20 and 6/)).toBeVisible()
  await expect(indInput).toHaveValue('15')

  await page.reload()
  await expect(card.getByText('6 rows of 26 lights. How many lights altogether?')).toBeVisible()
  await expect(card.getByRole('textbox', { name: 'Total lights' })).toHaveValue('15')
  await expect(card.getByRole('textbox', { name: 'How did you work it out? (optional)' })).toHaveValue('6 twenties plus 6 sixes')
  await expect(card.getByText(/break 26 into 20 and 6/)).toBeVisible()
  await assertNoOverflow()
  await page.screenshot({ path: 'test-results/transfer-after-reopen-390.png' })

  await card.getByRole('textbox', { name: 'Total lights' }).fill('6×26')
  await tap('Check answer')
  await expect(card.getByText('Enter one whole number.')).toBeVisible()
  await expect(card.getByRole('textbox', { name: 'Total lights' })).toHaveValue('6×26')

  await card.getByRole('textbox', { name: 'Total lights' }).fill('156')
  await tap('Check answer')
  await expect(card.getByText(/156 lights/)).toBeVisible()
  await expect(card.getByText('Your method was saved.')).toBeVisible()

  const nextResponse = page.waitForResponse(res => new URL(res.url()).pathname === '/api/next' && res.request().method() === 'GET' && res.ok())
  await expect(card.getByRole('link', { name: 'Take lesson check' })).toBeVisible()
  await card.getByRole('link', { name: 'Back to Learn' }).tap()
  await expect(page).toHaveURL(/\/learn(?:\?.*)?$/)
  const { primary } = await (await nextResponse).json()
  const head = page.getByRole('region', { name: 'Next up' }).getByRole('link').first()
  await expect(head).toHaveAttribute('href', primary.action.href)
  expect(primary.id).not.toBe('diagnostic')
  expect(primary.conceptId).toBeTruthy()
  await assertNoOverflow()
  await page.screenshot({ path: 'test-results/transfer-next-390.png' })
  await head.tap()
  await expect(page).toHaveURL(new URL(primary.action.href, page.url()).href)
  await expect(page.getByText('Could not load what to study next.')).toHaveCount(0)
  console.log('Placed learner followed Mathua choice', primary.kind, primary.conceptId, primary.reason)

  // Return separately to check both additional eligible practice forms.

  await page.goto('/learn?concept=arith.mult.double')
  await expect(card.getByText('7 rows of 24 lights. How many lights altogether?')).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  await expect(card.getByText(/blue circles per row/)).toHaveCount(0)
  await card.getByRole('textbox', { name: 'Total lights' }).fill('168')
  await tap('Check answer')
  await expect(card.getByText(/168 lights/)).toBeVisible()

  await page.goto('/learn?concept=arith.mult.double')
  await expect(card.getByText('Each of 6 boxes holds 22 lamps. How many lamps are there altogether?')).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  expect(await card.innerText()).not.toContain('×')

  await expect(card.getByRole('textbox', { name: 'Total lamps' })).toHaveValue('')
  await page.screenshot({ path: 'test-results/transfer-boxes-390.png' })
  await card.getByRole('textbox', { name: 'Total lamps' }).fill('122')
  await tap('Check answer')
  const boxCue = card.getByText(/122 is 120 plus 2/)
  await expect(boxCue).toBeVisible()
  await expect(boxCue).toContainText('each of the 6 boxes')
  await expect(card).not.toContainText('132')
  await expect(card.getByRole('button', { name: 'Need a hint?' })).toBeVisible()
  await expect(card.getByText(/6 groups of 20/)).toHaveCount(0)

  await page.reload()
  await expect(card.getByText('Each of 6 boxes holds 22 lamps. How many lamps are there altogether?')).toBeVisible()
  await card.getByRole('textbox', { name: 'Total lamps' }).fill('132')
  await tap('Check answer')
  await expect(card.getByText(/132 lamps/)).toBeVisible()
  await assertNoOverflow()
})

test('Transfer desktop (1280x800 keyboard): 7 x 24 direct transfer, count guard and optional method', async ({ page }) => {
  const id = process.env.GRADE4_DESKTOP_ID
  const token = process.env.GRADE4_DESKTOP_TOKEN
  if (!id || !token) throw new Error('Run through TestGrade4Browser')
  await page.addInitScript(({ id, token }) => {
    localStorage.setItem('mathua_guest_id', id)
    localStorage.setItem('mathua_guest_token', token)
  }, { id, token })

  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto('/learn?concept=arith.mult.double')
  const card = page.getByRole('region', { name: 'Lantern Observatory' })

  await expect(card.getByText('7 rows of 24 lights. How many lights altogether?')).toBeVisible()
  await expect(card.getByRole('img')).toHaveCount(0)
  await expect(card.getByText(/blue circles per row/)).toHaveCount(0)

  const totalInput = card.getByRole('textbox', { name: 'Total lights' })
  await totalInput.click()
  await totalInput.fill('7*24')
  await totalInput.press('Enter')
  await expect(card.getByText('Enter one whole number.')).toBeVisible()
  await expect(totalInput).toHaveValue('7*24')

  const altMethod = '7 × 25 − 7 = 168'
  const methodInput = card.getByRole('textbox', { name: 'How did you work it out? (optional)' })
  const draftSaved = page.waitForResponse((res) => {
    if (!res.url().includes('/api/study/lantern') || res.request().method() !== 'POST' || res.status() !== 200) return false
    try {
      const payload = res.request().postDataJSON() as { action?: string, draft?: string, method?: string } | null
      return payload?.action === 'draft' && payload?.draft === '16' && payload?.method === altMethod
    } catch {
      return false
    }
  })
  await totalInput.fill('16')
  await methodInput.fill(altMethod)
  await methodInput.blur()
  await draftSaved

  await page.reload()
  await expect(card.getByText('7 rows of 24 lights. How many lights altogether?')).toBeVisible()
  await expect(totalInput).toHaveValue('16')
  await expect(methodInput).toHaveValue(altMethod)

  await totalInput.fill('168')
  await totalInput.press('Enter')

  await expect(card.getByText(/168 lights/)).toBeVisible()
  await expect(card.getByText('Your method was saved.')).toBeVisible()
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
  expect(overflow).toBe(false)
  await page.screenshot({ path: 'test-results/transfer-desktop-1280.png' })
})
