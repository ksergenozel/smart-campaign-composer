import { describe, expect, it } from 'vitest'
import { nextScheduleMinute, scheduleUTC } from './schedule'

describe('local delivery scheduling', () => {
  it('uses the next full minute even at an exact minute or day boundary', () => {
    expect(nextScheduleMinute(new Date(2026, 11, 9, 23, 59))).toBe(
      '2026-12-10T00:00',
    )
  })

  it('converts valid local time to UTC and rejects past or normalized dates', () => {
    const now = new Date(2026, 11, 9, 12, 30, 1)
    expect(scheduleUTC('2026-12-09T12:31', now)).toBe(
      new Date(2026, 11, 9, 12, 31).toISOString(),
    )
    expect(scheduleUTC('2026-12-09T12:30', now)).toBeUndefined()
    expect(scheduleUTC('2027-02-30T12:30', now)).toBeUndefined()
    expect(scheduleUTC('', now)).toBeUndefined()
  })
})
