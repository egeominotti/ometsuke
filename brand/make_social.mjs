// Generates Ometsuke's public Open Graph social card (1200x630) and raster
// favicon / touch / manifest PNGs from the canonical brand SVGs and local fonts.
// Usage: node brand/make_social.mjs
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const brandDir = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(brandDir, '..')
const require = createRequire(join(repoRoot, 'web/package.json'))
const { chromium } = require('playwright')

const fontDir = join(repoRoot, 'site/node_modules/@fontsource')
const fontDataUri = (rel) =>
  `data:font/woff2;base64,${readFileSync(join(fontDir, rel)).toString('base64')}`
const svgDataUri = (name) =>
  `data:image/svg+xml;base64,${readFileSync(join(brandDir, name)).toString('base64')}`
const wordmarkSvg = readFileSync(join(brandDir, 'ometsuke-wordmark.svg'), 'utf8')
  .replace(/<rect[^>]*\/>/, '')

function buildOgHtml() {
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<style>
  @font-face { font-family: 'Jost'; font-weight: 500;
    src: url('${fontDataUri('jost/files/jost-latin-500-normal.woff2')}') format('woff2'); }
  @font-face { font-family: 'IBM Plex Sans'; font-weight: 400;
    src: url('${fontDataUri('ibm-plex-sans/files/ibm-plex-sans-latin-400-normal.woff2')}') format('woff2'); }
  @font-face { font-family: 'IBM Plex Sans'; font-weight: 600;
    src: url('${fontDataUri('ibm-plex-sans/files/ibm-plex-sans-latin-600-normal.woff2')}') format('woff2'); }
  @font-face { font-family: 'IBM Plex Mono'; font-weight: 400;
    src: url('${fontDataUri('ibm-plex-mono/files/ibm-plex-mono-latin-400-normal.woff2')}') format('woff2'); }
  @font-face { font-family: 'IBM Plex Mono'; font-weight: 500;
    src: url('${fontDataUri('ibm-plex-mono/files/ibm-plex-mono-latin-500-normal.woff2')}') format('woff2'); }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    width: 1200px; height: 630px; padding: 36px; display: flex;
    background-color: #151619; color: #e9e9ec; font-family: 'IBM Plex Sans', sans-serif;
    background-image: radial-gradient(#25262b 1.25px, transparent 1.25px);
    background-size: 24px 24px;
  }
  .frame {
    position: relative; width: 100%; height: 100%; padding: 44px 48px;
    border: 1px solid #2a2b30; background: rgba(21, 22, 25, 0.92);
    display: grid; grid-template-columns: 1.44fr 1fr; gap: 40px;
  }
  .tick { position: absolute; width: 14px; height: 14px; border-color: #8db9f7; border-style: solid; }
  .tl { top: -1px; left: -1px; border-width: 2px 0 0 2px; }
  .tr { top: -1px; right: -1px; border-width: 2px 2px 0 0; }
  .bl { bottom: -1px; left: -1px; border-width: 0 0 2px 2px; }
  .br { bottom: -1px; right: -1px; border-width: 0 2px 2px 0; }
  .left { display: flex; flex-direction: column; justify-content: space-between; }
  .brand-row { display: flex; align-items: center; gap: 14px; }
  .mark { width: 38px; height: 38px; display: block; }
  .wordmark svg { height: 22px; width: auto; display: block; }
  .badge {
    margin-left: 8px; padding: 5px 10px; border: 1px solid #2a2b30; background: #1a1b1e;
    font-family: 'IBM Plex Mono', monospace; font-size: 12px; font-weight: 500;
    letter-spacing: 0.08em; text-transform: uppercase; color: #8db9f7;
  }
  h1 {
    margin-top: 26px; font-family: 'Jost', sans-serif; font-weight: 500;
    font-size: 46px; line-height: 53px; letter-spacing: -0.015em; color: #e9e9ec;
  }
  .sub { margin-top: 20px; font-size: 19px; line-height: 29px; color: #a3a4ab; max-width: 590px; }
  .tags { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 28px; }
  .tag {
    padding: 6px 11px; border: 1px solid #2a2b30; background: #1a1b1e;
    font-family: 'IBM Plex Mono', monospace; font-size: 12px; font-weight: 500;
    letter-spacing: 0.06em; text-transform: uppercase;
  }
  .t-blue { color: #8db9f7; border-color: #2f4362; }
  .t-amber { color: #e9a23b; border-color: #5c441e; }
  .t-green { color: #6fcd83; border-color: #264d31; }
  .t-red { color: #e27b62; border-color: #592e25; }
  .footer-line {
    display: flex; align-items: center; justify-content: space-between;
    padding-top: 18px; border-top: 1px solid #2a2b30;
    font-family: 'IBM Plex Mono', monospace; font-size: 14px; color: #a3a4ab;
  }
  .domain { color: #f2d98a; font-weight: 500; }
  .right {
    border: 1px solid #2a2b30; background: #1a1b1e; padding: 20px;
    display: flex; flex-direction: column; justify-content: space-between;
  }
  .panel-head {
    display: flex; align-items: center; justify-content: space-between;
    border-bottom: 1px solid #2a2b30; padding-bottom: 12px;
    font-family: 'IBM Plex Mono', monospace; font-size: 12px;
    letter-spacing: 0.06em; text-transform: uppercase; color: #a3a4ab;
  }
  .live-dot { display: inline-flex; align-items: center; gap: 7px; color: #6fcd83; }
  .dot { width: 8px; height: 8px; background: #6fcd83; display: inline-block; }
  .emblem-wrap {
    display: flex; align-items: center; gap: 18px; padding: 16px;
    border: 1px solid #2a2b30; background: #111113;
  }
  .emblem { width: 112px; height: 112px; display: block; flex-shrink: 0; }
  .emblem-copy { display: flex; flex-direction: column; gap: 6px; }
  .emblem-kicker {
    font-family: 'IBM Plex Mono', monospace; font-size: 11px;
    letter-spacing: 0.08em; text-transform: uppercase; color: #f2d98a;
  }
  .emblem-title { font-size: 17px; font-weight: 600; color: #e9e9ec; line-height: 22px; }
  .emblem-desc { font-size: 13px; color: #a3a4ab; line-height: 19px; }
  .metrics { display: flex; flex-direction: column; gap: 10px; }
  .row {
    display: flex; align-items: center; justify-content: space-between;
    padding: 11px 14px; border: 1px solid #2a2b30; background: #111113;
    font-family: 'IBM Plex Mono', monospace; font-size: 13px;
  }
  .row-label { color: #e9e9ec; font-weight: 500; }
  .row-val { font-size: 12px; letter-spacing: 0.04em; text-transform: uppercase; }
  .c-blue { color: #8db9f7; }
  .c-amber { color: #e9a23b; }
  .c-green { color: #6fcd83; }
  .c-red { color: #e27b62; }
</style>
</head>
<body>
  <div class="frame">
    <span class="tick tl"></span><span class="tick tr"></span>
    <span class="tick bl"></span><span class="tick br"></span>
    <div class="left">
      <div>
        <div class="brand-row">
          <img class="mark" src="${svgDataUri('ometsuke-mark.svg')}" alt="" />
          <div class="wordmark">${wordmarkSvg}</div>
          <span class="badge">x86_64 + ARM64</span>
        </div>
        <h1>Runtime security for Linux servers, IoT, and AI agents.</h1>
        <p class="sub">
          Kernel Live, Firewall Live, Memory Forensics, and central Hub offloading
          from Raspberry Pi edge gateways to regulated fleets.
        </p>
        <div class="tags">
          <span class="tag t-blue">Kernel Live</span>
          <span class="tag t-amber">Firewall Live</span>
          <span class="tag t-green">Memory Forensics</span>
          <span class="tag t-red">Zero Auto-Kill</span>
        </div>
      </div>
      <div class="footer-line">
        <span>&lt; 0.3 ms Query · 1.9M+ Verified States · Self-Hosted</span>
        <span class="domain">ometsuke.dev</span>
      </div>
    </div>
    <div class="right">
      <div class="panel-head">
        <span>Protection Layers</span>
        <span class="live-dot"><span class="dot"></span>Monitor First</span>
      </div>
      <div class="emblem-wrap">
        <img class="emblem" src="${svgDataUri('ometsuke-icon.svg')}" alt="" />
        <div class="emblem-copy">
          <div class="emblem-kicker">Hub Offloading</div>
          <div class="emblem-title">Servers, IoT &amp; edge hosts</div>
          <div class="emblem-desc">Lean ARM64 edge agent. Heavy analysis stays on your Hub.</div>
        </div>
      </div>
      <div class="metrics">
        <div class="row"><span class="row-label">Kernel Live</span><span class="row-val c-blue">User to OS Stream</span></div>
        <div class="row"><span class="row-label">Firewall Live</span><span class="row-val c-amber">Workload Egress</span></div>
        <div class="row"><span class="row-label">Memory Forensics</span><span class="row-val c-green">Read-Only Capture</span></div>
        <div class="row"><span class="row-label">Human Approval</span><span class="row-val c-red">Dual Seal Required</span></div>
      </div>
    </div>
  </div>
</body>
</html>`
}

async function renderIcon(page, svgFile, size, outFile) {
  await page.setViewportSize({ width: size, height: size })
  await page.setContent(
    `<!doctype html><html><body style="margin:0;padding:0;width:${size}px;height:${size}px;background:#151619;overflow:hidden;"><img src="${svgDataUri(svgFile)}" width="${size}" height="${size}" style="display:block;width:${size}px;height:${size}px;" /></body></html>`,
    { waitUntil: 'load' },
  )
  await page.screenshot({ path: join(brandDir, outFile), type: 'png' })
}

const browser = await chromium.launch()
try {
  const page = await browser.newPage({ deviceScaleFactor: 1 })
  await page.setViewportSize({ width: 1200, height: 630 })
  await page.setContent(buildOgHtml(), { waitUntil: 'load' })
  await page.evaluate(() => document.fonts.ready)
  await page.screenshot({ path: join(brandDir, 'og-card.png'), type: 'png' })

  await renderIcon(page, 'ometsuke-mark.svg', 32, 'favicon-32.png')
  await renderIcon(page, 'ometsuke-mark.svg', 48, 'favicon-48.png')
  await renderIcon(page, 'ometsuke-mark.svg', 96, 'favicon-96.png')
  await renderIcon(page, 'ometsuke-icon.svg', 180, 'apple-touch-icon.png')
  await renderIcon(page, 'ometsuke-icon.svg', 192, 'icon-192.png')
  await renderIcon(page, 'ometsuke-icon.svg', 512, 'icon-512.png')
} finally {
  await browser.close()
}

console.log('Generated brand/og-card.png and raster favicon/touch/manifest PNGs.')
