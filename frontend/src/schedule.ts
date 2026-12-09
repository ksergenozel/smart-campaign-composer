function localMinute(date: Date) {
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000)
  return local.toISOString().slice(0, 16)
}

export function nextScheduleMinute(now = new Date()) {
  return localMinute(
    new Date((Math.floor(now.getTime() / 60_000) + 1) * 60_000),
  )
}

export function scheduleUTC(value: string, now = new Date()) {
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/.test(value)) return
  const date = new Date(value)
  if (!(date > now) || localMinute(date) !== value) return
  // A repeated local minute has two possible UTC times after a clock change.
  const later = new Date(date.getTime() + 86_400_000)
  const offsetChange = later.getTimezoneOffset() - date.getTimezoneOffset()
  if (
    offsetChange > 0 &&
    localMinute(new Date(date.getTime() + offsetChange * 60_000)) === value
  )
    return
  return date.toISOString()
}
