export type SettingName = 'other-people' | 'own-agents-talk' | 'own-agents-talk-limit' | 'images'

// Leads to one setting on the settings page, which gets the keyboard focus there.
export const settingsAddress = (setting: SettingName) => ({ path: '/settings', query: { setting } })
