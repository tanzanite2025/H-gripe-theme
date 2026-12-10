import { expect, test } from '@playwright/test'

const storefrontUrl = process.env.STOREFRONT_URL || 'http://127.0.0.1:9100'

test('server-rendered topology options survive a failed duplicate hydration request', async ({ page }) => {
  const interceptedTopologyRequests: string[] = []

  await page.route('**/wheelset-lacing/topologies', async (route) => {
    interceptedTopologyRequests.push(route.request().url())
    await route.fulfill({
      status: 503,
      contentType: 'application/json',
      body: JSON.stringify({ message: 'Temporary topology catalog failure' }),
    })
  })

  await page.goto(`${storefrontUrl}/tools/spoke-lacing-topology-simulator`)

  const topologyOptions = page.locator('.hole-pill-grid button')
  await expect(topologyOptions.first()).toBeVisible()
  await expect(topologyOptions).not.toHaveCount(0)
  expect(interceptedTopologyRequests).toEqual([])
})

test('geometry request failures are reported accurately and can be retried', async ({ page }) => {
  let geometryPostAttempts = 0

  await page.route('**/wheelset-lacing/display-geometry', async (route) => {
    if (route.request().method() !== 'POST') {
      await route.continue()
      return
    }

    geometryPostAttempts += 1
    if (geometryPostAttempts === 1) {
      await route.fulfill({
        status: 503,
        contentType: 'application/json',
        body: JSON.stringify({ message: 'Temporary geometry service failure' }),
      })
      return
    }

    await route.continue()
  })

  await page.goto(`${storefrontUrl}/tools/spoke-lacing-topology-simulator`)
  await page.waitForFunction(() => Boolean((document.querySelector('#__nuxt') as HTMLElement & { __vue_app__?: unknown } | null)?.__vue_app__))
  await page.getByRole('button', { name: '16H (1:1)' }).click()

  await expect(page.locator('[data-selection="16"]')).toHaveAttribute('aria-pressed', 'true')
  await expect.poll(() => geometryPostAttempts).toBe(1)
  await expect(page.locator('#status-title-text')).toHaveText('Topology preview temporarily unavailable')
  const retryButton = page.locator('.topology-preview-column button')
  await expect(retryButton).toBeVisible()
  await retryButton.click()

  await expect(page.locator('#status-title-text')).toHaveText('TOPOLOGY PREVIEW: preview generated')
  expect(geometryPostAttempts).toBe(2)
})
