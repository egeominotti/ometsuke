/* Text identity (plan Decision 8): the visible text of the reference and of the interface is equal. */
import type { Page } from '@playwright/test'

/** Lines with their whitespace collapsed, empty lines dropped. */
export function textLines(raw: string): string[] {
  return raw
    .split('\n')
    .map((line) => line.replace(/\s+/g, ' ').trim())
    .filter((line) => line !== '')
}

/**
 * The page's visible lines, as `innerText` gives them, except that a `<select>` gives only its
 * selected option, an `<input>` or `<textarea>` its value or else its placeholder, and text inside
 * an element whose box is 1px by 1px or smaller is left out (visually hidden labels, the skip link).
 * The page is changed for the reading and put back at once.
 */
export async function visibleText(page: Page): Promise<string[]> {
  const raw = await page.evaluate(() => {
    const undo: (() => void)[] = []
    const hide = (el: HTMLElement): void => {
      const style = el.getAttribute('style')
      el.style.setProperty('display', 'none', 'important')
      undo.push(() => {
        if (style === null) el.removeAttribute('style')
        else el.setAttribute('style', style)
      })
    }
    const stand = (el: HTMLElement, text: string): void => {
      const span = document.createElement('span')
      span.textContent = text
      el.after(span)
      undo.push(() => {
        span.remove()
      })
      hide(el)
    }
    const NO_TEXT = ['hidden', 'checkbox', 'radio', 'range', 'color', 'file', 'image']
    const tiny = [...document.body.querySelectorAll<HTMLElement>('*')].filter((el) => {
      if (el.closest('select') !== null || getComputedStyle(el).display === 'contents') return false
      const box = el.getBoundingClientRect()
      return box.width <= 1 && box.height <= 1 && el.textContent !== ''
    })
    const controls = [...document.body.querySelectorAll<HTMLElement>('select, input, textarea')]
    for (const el of tiny) hide(el)
    for (const el of controls) {
      if (tiny.some((t) => t.contains(el))) continue
      if (el instanceof HTMLSelectElement) stand(el, el.selectedOptions[0]?.text ?? '')
      else if (el instanceof HTMLInputElement) stand(el, NO_TEXT.includes(el.type) ? '' : el.value || el.placeholder)
      else if (el instanceof HTMLTextAreaElement) stand(el, el.value || el.placeholder)
    }
    try {
      return document.body.innerText
    } finally {
      for (const step of undo.reverse()) step()
    }
  })
  return textLines(raw)
}

export interface TextDiff {
  /** Lines of the reference the interface does not show, in order. */
  missing: string[]
  /** Lines the interface shows that the reference does not, in order. */
  extra: string[]
}

/** The lines outside a longest common subsequence of the two texts. */
export function diffLines(expected: string[], actual: string[]): TextDiff {
  const n = expected.length
  const m = actual.length
  // lcs[i][j]: the length of the longest common subsequence of expected[i:] and actual[j:].
  const lcs = Array.from({ length: n + 1 }, () => new Array<number>(m + 1).fill(0))
  const at = (i: number, j: number): number => lcs[i]?.[j] ?? 0
  for (let i = n - 1; i >= 0; i--) {
    const row = lcs[i] ?? []
    for (let j = m - 1; j >= 0; j--) {
      row[j] = expected[i] === actual[j] ? at(i + 1, j + 1) + 1 : Math.max(at(i + 1, j), at(i, j + 1))
    }
  }
  const missing: string[] = []
  const extra: string[] = []
  let i = 0
  let j = 0
  while (i < n || j < m) {
    if (i < n && j < m && expected[i] === actual[j]) {
      i++
      j++
    } else if (j >= m || (i < n && at(i + 1, j) >= at(i, j + 1))) {
      missing.push(expected[i++] ?? '')
    } else {
      extra.push(actual[j++] ?? '')
    }
  }
  return { missing, extra }
}
