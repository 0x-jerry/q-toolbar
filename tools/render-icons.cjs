// Renders design/logo.svg and design/tray.svg to the PNGs the app embeds.
// Needs Microsoft Edge (or Chrome) for headless rendering.
// Run from the repository root: node tools/render-icons.cjs
const fs = require('node:fs')
const path = require('node:path')
const { execFileSync } = require('node:child_process')

const root = path.join(__dirname, '..')
const design = path.join(root, 'design')

const candidates = [
  process.env.EDGE,
  'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
  'C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe',
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
].filter(Boolean)
const browser = candidates.find((p) => fs.existsSync(p))
if (!browser) {
  console.error('No Edge or Chrome found; set EDGE=/path/to/browser')
  process.exit(1)
}

function render(svgFile, size, outFile) {
  const svg = fs
    .readFileSync(path.join(design, svgFile), 'utf8')
    .replace(/width="\d+" height="\d+"/, `width="${size}" height="${size}"`)
  const html = path.join(design, '.render.html')
  fs.writeFileSync(
    html,
    `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;background:transparent;overflow:hidden}svg{display:block}</style></head><body>${svg}</body></html>`,
  )

  const out = path.resolve(outFile)
  fs.mkdirSync(path.dirname(out), { recursive: true })
  execFileSync(
    browser,
    [
      '--headless=new',
      '--disable-gpu',
      '--hide-scrollbars',
      '--force-device-scale-factor=1',
      `--window-size=${size},${size}`,
      '--default-background-color=00000000',
      '--no-first-run',
      `--user-data-dir=${path.join(design, '.edge-profile')}`,
      `--screenshot=${out}`,
      `file:///${html.replace(/\\/g, '/')}`,
    ],
    { stdio: 'ignore' },
  )
  console.log(`${outFile} (${size}px)`)
}

render('logo.svg', 1024, path.join(root, 'resources/icon.png'))
render('tray.svg', 32, path.join(root, 'resources/tray.png'))
render('logo.svg', 512, path.join(design, 'icon-512.png'))
render('logo.svg', 128, path.join(design, 'icon-128.png'))

fs.rmSync(path.join(design, '.render.html'), { force: true })
fs.rmSync(path.join(design, '.edge-profile'), { recursive: true, force: true })
