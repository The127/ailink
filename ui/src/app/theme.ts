const stored = 'ailink.theme'

export type Theme = 'system' | 'light' | 'dark'

export function chosenTheme(): Theme {
  const theme = localStorage.getItem(stored)
  return theme === 'light' || theme === 'dark' ? theme : 'system'
}

export function restoreTheme() {
  showTheme(chosenTheme())
}

export function chooseTheme(theme: Theme) {
  if (theme === 'system') localStorage.removeItem(stored)
  else localStorage.setItem(stored, theme)
  showTheme(theme)
}

function showTheme(theme: Theme) {
  if (theme === 'system') delete document.documentElement.dataset.theme
  else document.documentElement.dataset.theme = theme
}
