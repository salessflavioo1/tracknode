import { useSyncExternalStore } from 'react'

// Navegação do painel sem recarregar a página. Uma dependência de rotas seria mais do que estas telas pedem.
const CHANGED = 'tracknode:rota'

function subscribe(onChange: () => void): () => void {
  window.addEventListener('popstate', onChange)
  window.addEventListener(CHANGED, onChange)
  return () => {
    window.removeEventListener('popstate', onChange)
    window.removeEventListener(CHANGED, onChange)
  }
}

export const usePathname = (): string => useSyncExternalStore(subscribe, () => window.location.pathname)

export function navigate(to: string): void {
  window.history.pushState(null, '', to)
  window.dispatchEvent(new Event(CHANGED))
  window.scrollTo(0, 0)
}
