export type StorefrontSocialSharePlatform = 'facebook' | 'x' | 'whatsapp' | 'linkedin' | 'reddit'

export interface StorefrontSocialShareContent {
  url: string
  title: string
  description?: string
  shareText?: string
}

export const buildStorefrontSocialPlatformShareUrl = (
  platform: StorefrontSocialSharePlatform,
  content: StorefrontSocialShareContent,
): string => {
  const encodedUrl = encodeURIComponent(content.url)
  const encodedTitle = encodeURIComponent(content.title.trim())
  const shareText = content.shareText?.trim()
  const encodedShareText = encodeURIComponent(
    [shareText || content.title.trim(), shareText ? '' : content.description?.trim(), content.url]
      .filter(Boolean)
      .join('\n\n'),
  )

  switch (platform) {
    case 'facebook':
      return `https://www.facebook.com/sharer/sharer.php?u=${encodedUrl}${shareText ? `&quote=${encodeURIComponent(shareText)}` : ''}`
    case 'x':
      return `https://x.com/intent/post?url=${encodedUrl}&text=${shareText ? encodeURIComponent(shareText) : encodedTitle}`
    case 'whatsapp':
      return `https://wa.me/?text=${encodedShareText}`
    case 'linkedin':
      return `https://www.linkedin.com/sharing/share-offsite/?url=${encodedUrl}`
    case 'reddit':
      return `https://www.reddit.com/submit?url=${encodedUrl}&title=${shareText ? encodeURIComponent(shareText.replace(/\s*\n\s*/g, ' · ')) : encodedTitle}`
  }
  return content.url
}
