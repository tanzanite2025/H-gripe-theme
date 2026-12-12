import { defineEventHandler, getRequestURL, sendRedirect } from 'h3'
import type { H3Event } from 'h3'

const legacyCompanyOurStoryAssetPathPrefix = '/company/ourstory/'
const currentCompanyOurStoryAssetPathPrefix = '/media/company/ourstory/'

function redirectLegacyCompanyOurStoryAssetPath(event: H3Event) {
  const requestURL = getRequestURL(event)
  const legacyAssetPath = requestURL.pathname.slice(legacyCompanyOurStoryAssetPathPrefix.length)
  const currentAssetPath = `${currentCompanyOurStoryAssetPathPrefix}${legacyAssetPath}${requestURL.search}`

  return sendRedirect(event, currentAssetPath, 308)
}

export default defineEventHandler((event) => redirectLegacyCompanyOurStoryAssetPath(event))
