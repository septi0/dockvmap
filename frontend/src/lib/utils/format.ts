const dateTimeFormat = new Intl.DateTimeFormat(undefined, {
  year: 'numeric',
  month: 'short',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  hour12: false,
})

export function formatDate(value: string | undefined, fallback = '-'): string {
  if (!value) return fallback

  const date = new Date(value)

  return Number.isNaN(date.getTime()) ? fallback : dateTimeFormat.format(date)
}

export function formatNumber(value: number): string {
  return value.toLocaleString()
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`

  const units = ['KB', 'MB', 'GB', 'TB']
  let value = bytes / 1024
  let unit = 0

  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }

  return `${value < 10 ? value.toFixed(1) : Math.round(value)} ${units[unit]}`
}

export function formatRelativeTime(
  value: string | number | undefined,
  fallback = '-',
  reference = Date.now(),
): string {
  if (value === undefined || value === '') return fallback

  const time = new Date(value).getTime()

  if (Number.isNaN(time)) return fallback

  const diffMs = time - reference
  const abs = Math.abs(diffMs)

  if (abs < 60_000) return diffMs > 0 ? 'any moment' : 'just now'

  const mins = Math.round(abs / 60_000)
  const hours = Math.round(abs / 3_600_000)
  const days = Math.round(abs / 86_400_000)
  const magnitude = mins < 60 ? `${mins}m` : hours < 24 ? `${hours}h` : `${days}d`

  return diffMs >= 0 ? `in ${magnitude}` : `${magnitude} ago`
}

export function formatAuditType(type: string): string {
  const label = type.toLowerCase().replaceAll('_', ' ')
  return label.charAt(0).toUpperCase() + label.slice(1)
}

export function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return '-'

  const units: [string, number][] = [
    ['d', 86400],
    ['h', 3600],
    ['m', 60],
    ['s', 1],
  ]

  const rounded = Math.max(1, Math.round(seconds))
  const largest = units.findIndex(([, size]) => rounded >= size)
  const [suffix, size] = units[largest]
  const parts = [`${Math.floor(rounded / size)}${suffix}`]
  const next = units[largest + 1]

  if (next) {
    const amount = Math.floor((rounded % size) / next[1])
    if (amount > 0) parts.push(`${amount}${next[0]}`)
  }

  return parts.join(' ')
}

export function toRfc3339DayStart(date: string): string | undefined {
  return date ? new Date(`${date}T00:00:00`).toISOString() : undefined
}

export function toRfc3339DayEnd(date: string): string | undefined {
  return date ? new Date(`${date}T23:59:59`).toISOString() : undefined
}

export function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function formatCount(count: number, noun: string, plural = `${noun}s`): string {
  return `${formatNumber(count)} ${count === 1 ? noun : plural}`
}

export function formatList(items: string[]): string {
  return items.length < 2 ? items.join('') : `${items.slice(0, -1).join(', ')} and ${items[items.length - 1]}`
}

export function allCount(count: number): string {
  return count === 2 ? 'both' : `all ${count}`
}

export function allImages(count: number): string {
  return count === 2 ? 'both images' : `all ${count} images`
}

export function shortDigest(digest: string): string {
  const [algorithm, hex] = digest.split(':')

  return hex ? `${algorithm}:${hex.slice(0, 12)}` : digest
}

export function imageParts(image: string): string[] {
  return image.split(/(?<=[/:@.])/)
}
