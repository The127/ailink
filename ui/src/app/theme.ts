const stored = 'ailink.theme'

export function restoreTheme() {
  const theme = localStorage.getItem(stored)
  if (theme) document.documentElement.dataset.theme = theme
}

export function switchTheme() {
  const shown = document.documentElement.dataset.theme
  const dark = shown ? shown === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches
  const next = dark ? 'light' : 'dark'
  document.documentElement.dataset.theme = next
  localStorage.setItem(stored, next)
}
