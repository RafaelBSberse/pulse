import { createI18n } from 'vue-i18n'
import ptBR from './pt-BR'
import en from './en'

function initialLocale(): 'pt-BR' | 'en' {
  try {
    const saved = localStorage.getItem('pulso:lang')
    if (saved === 'pt-BR' || saved === 'en') return saved
  } catch {
    /* ignore */
  }
  return navigator.language?.toLowerCase().startsWith('pt') ? 'pt-BR' : 'en'
}

export const i18n = createI18n({
  legacy: false,
  locale: initialLocale(),
  fallbackLocale: 'pt-BR',
  messages: { 'pt-BR': ptBR, en },
})

export function setLocale(l: 'pt-BR' | 'en') {
  i18n.global.locale.value = l
  document.documentElement.lang = l
  try {
    localStorage.setItem('pulso:lang', l)
  } catch {
    /* ignore */
  }
}
