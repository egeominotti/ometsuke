import { useEffect, useRef } from 'react'
import { useNavigate } from 'react-router'
import { assetUrl } from '@/data/content'
import { useTheme, type Theme } from '@/theme/ThemeContext'

function decodeBase64Utf8(b64: string): string {
  const bin = atob(b64)
  const bytes = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
  return new TextDecoder().decode(bytes)
}

async function renderMermaidDiagrams(container: HTMLElement, theme: Theme): Promise<void> {
  const nodes = container.querySelectorAll<HTMLElement>('.om-mermaid[data-graph]')
  if (nodes.length === 0) return

  const { default: mermaid } = await import('mermaid')
  const dark = theme === 'dark'
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: 'strict',
    theme: 'base',
    fontFamily: '"IBM Plex Sans", system-ui, sans-serif',
    themeVariables: dark
      ? {
          background: '#111113',
          primaryColor: '#1a1b1e',
          primaryTextColor: '#e9e9ec',
          primaryBorderColor: '#74767e',
          lineColor: '#8db9f7',
          secondaryColor: '#222327',
          tertiaryColor: '#151619',
          edgeLabelBackground: '#151619',
          clusterBkg: '#151619',
          clusterBorder: '#2a2b30',
        }
      : {
          background: '#e9e9e6',
          primaryColor: '#ffffff',
          primaryTextColor: '#151619',
          primaryBorderColor: '#7a7a76',
          lineColor: '#1f5fbf',
          secondaryColor: '#f4f4f2',
          tertiaryColor: '#ffffff',
          edgeLabelBackground: '#f4f4f2',
          clusterBkg: '#f4f4f2',
          clusterBorder: '#d6d6d2',
        },
  })

  let idx = 0
  for (const el of nodes) {
    const b64 = el.dataset.graph
    if (!b64) continue
    try {
      const source = decodeBase64Utf8(b64)
      const id = `om-mmd-${Date.now()}-${idx++}`
      const { svg } = await mermaid.render(id, source)
      el.innerHTML = svg
    } catch {
      // Keep fallback pre text on diagram parse issue.
    }
  }
}

export function DocProse({ html }: { html: string }) {
  const ref = useRef<HTMLDivElement>(null)
  const navigate = useNavigate()
  const { theme } = useTheme()

  useEffect(() => {
    const el = ref.current
    if (!el) return

    // Hydrate theme-synced screenshot figures embedded in Markdown.
    for (const fig of el.querySelectorAll<HTMLElement>('figure.om-shot[data-shot-base]')) {
      const base = fig.dataset.shotBase ?? ''
      const alt = fig.dataset.shotAlt ?? ''
      const src = assetUrl(`screenshots/${base}-${theme}.png`)
      fig.innerHTML = ''
      const img = document.createElement('img')
      img.src = src
      img.alt = alt
      img.loading = 'lazy'
      const cap = document.createElement('figcaption')
      cap.textContent = alt || `${base} (${theme} theme)`
      fig.append(img, cap)
    }

    void renderMermaidDiagrams(el, theme)
  }, [html, theme])

  useEffect(() => {
    const el = ref.current
    if (!el) return

    const onClick = (ev: MouseEvent) => {
      const target = ev.target as HTMLElement | null
      if (!target) return

      const copyBtn = target.closest<HTMLButtonElement>('button.om-copy-btn[data-copy-b64]')
      if (copyBtn) {
        const text = decodeBase64Utf8(copyBtn.dataset.copyB64 ?? '')
        void navigator.clipboard?.writeText(text).then(() => {
          copyBtn.textContent = 'Copied'
          window.setTimeout(() => {
            copyBtn.textContent = 'Copy'
          }, 1500)
        })
        return
      }

      const link = target.closest<HTMLAnchorElement>('a[data-doc-link="true"]')
      if (link && !ev.metaKey && !ev.ctrlKey && !ev.shiftKey && !ev.altKey) {
        const route = link.dataset.docRoute ?? link.getAttribute('href')
        if (route && route.startsWith('/')) {
          ev.preventDefault()
          void navigate(route)
        }
      }
    }

    el.addEventListener('click', onClick)
    return () => el.removeEventListener('click', onClick)
  }, [navigate])

  return <div ref={ref} className="om-prose" dangerouslySetInnerHTML={{ __html: html }} />
}
