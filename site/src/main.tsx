import { StrictMode } from 'react'
import { createRoot, hydrateRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { App } from '@app-entry'
import './theme/app.css'

const base = (import.meta.env.BASE_URL || '/').replace(/\/$/, '') || '/'
const rootEl = document.getElementById('root')!
const tree = (
  <StrictMode>
    <BrowserRouter basename={base}>
      <App />
    </BrowserRouter>
  </StrictMode>
)

const currentPath =
  (base !== '/' && window.location.pathname.startsWith(base)
    ? window.location.pathname.slice(base.length)
    : window.location.pathname
  ).replace(/\/+$/, '') || '/'

if (rootEl.dataset.prerenderRoute === currentPath) {
  hydrateRoot(rootEl, tree)
} else {
  createRoot(rootEl).render(tree)
}
