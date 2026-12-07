// Night (Ember Atelier copper-on-ink) or Print (parchment daylight); kept in this browser.
export type Theme = 'night' | 'print'
const KEY = 'nixmgr.theme'
const CALM = 'nixmgr.calm'

export const theme = $state({
  name: (typeof localStorage !== 'undefined' && localStorage.getItem(KEY) === 'print' ? 'print' : 'night') as Theme,
  calm: typeof localStorage !== 'undefined' && localStorage.getItem(CALM) === '1',
})

export function applyTheme(name: Theme = theme.name) {
  theme.name = name
  if (name === 'print') document.documentElement.dataset.theme = 'print'
  else delete document.documentElement.dataset.theme
  localStorage.setItem(KEY, name)
  applyCalm(theme.calm)
}

export function applyCalm(on: boolean = theme.calm) {
  theme.calm = on
  if (typeof document === 'undefined') return
  if (on) document.documentElement.setAttribute('data-calm', '')
  else document.documentElement.removeAttribute('data-calm')
  localStorage.setItem(CALM, on ? '1' : '0')
}
