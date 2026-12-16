// 用量页的数字格式（设定 › 用量）。

import { locale } from './i18n'

/**
 * 把 token 数写成好读的样子：1234 → 1,234；12345 → 1.2 万（英文界面：12.3K、1.2M）
 */
export function formatTokens(n: number | undefined): string {
  const value = n ?? 0
  if (locale === 'en') {
    if (value < 10_000) return value.toLocaleString('en-US')
    return new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 }).format(value)
  }
  if (value >= 100_000_000) return `${(value / 100_000_000).toFixed(2)} 亿` // i18n-ignore
  if (value >= 10_000) return `${(value / 10_000).toFixed(value >= 1_000_000 ? 0 : 1)} 万` // i18n-ignore
  return value.toLocaleString('en-US')
}
