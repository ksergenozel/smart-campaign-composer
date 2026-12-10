export const channelOptions = [
  { id: 'sms', label: 'SMS' },
  { id: 'email', label: 'E-posta' },
] as const

export type Channel = (typeof channelOptions)[number]['id']
export const allChannels = channelOptions.map(({ id }) => id)

export function selectedChannelCounts<
  T extends { sms_eligible_count: number; email_eligible_count: number },
>(groups: T[], channels: readonly Channel[]): T[] {
  return groups.map((group) => ({
    ...group,
    sms_eligible_count: channels.includes('sms') ? group.sms_eligible_count : 0,
    email_eligible_count: channels.includes('email')
      ? group.email_eligible_count
      : 0,
  }))
}
