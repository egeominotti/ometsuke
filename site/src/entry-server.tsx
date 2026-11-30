import { renderToString } from 'react-dom/server'
import { StaticRouter } from 'react-router'
import { App } from '@app-entry'

export function render(url: string, basename: string): string {
  const cleanBase = basename.replace(/\/$/, '') || '/'
  const fullUrl = cleanBase === '/' ? url : `${cleanBase}${url === '/' ? '/' : url}`
  return renderToString(
    <StaticRouter basename={cleanBase} location={fullUrl}>
      <App />
    </StaticRouter>,
  )
}
