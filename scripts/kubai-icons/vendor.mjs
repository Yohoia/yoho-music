#!/usr/bin/env node
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { copyFileSync, cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const repository = 'https://github.com/kubai087/kubai-icons.git'
const tag = 'v3.0.1'
const commit = 'cfd35f0a53969ad6c08668f25945ad55a03fb0b4'
const stroke = '1.75'
const color = 'currentColor'
const root = fileURLToPath(new URL('../../', import.meta.url))
const assets = join(root, 'internal/app/icon')

const solid = [
  'arrow-right', 'bookmark', 'calendar', 'chart-bar', 'check', 'chevron-down',
  'chevron-left', 'clock', 'compass', 'database', 'disc', 'download',
  'flask', 'folder', 'globe', 'heart', 'history', 'laptop', 'log-out', 'maximize',
  'message-circle', 'message-square-text', 'minimize', 'monitor', 'moon', 'more-horizontal',
  'music-2', 'pause', 'play', 'playlist', 'plus', 'podcast', 'puzzle', 'qr-code',
  'radio-tower', 'repeat', 'repeat-1', 'rotate-cw', 'rows', 'search', 'settings',
  'shuffle', 'skip-back', 'skip-forward', 'sparkle', 'star', 'store', 'subtitles',
  'sun', 'terminal', 'thumbs-up', 'user', 'volume', 'volume-1', 'volume-2',
  'volume-x', 'x', 'zap',
]

const outline = ['heart', 'message-square-text', 'repeat', 'rows', 'shuffle', 'thumbs-up']
const temporary = mkdtempSync(join(tmpdir(), 'yoho-kubai-icons-'))
const upstream = join(temporary, 'upstream')
const exports = join(temporary, 'svg')

function git(...args) {
  return execFileSync('git', args, { cwd: upstream, encoding: 'utf8' }).trim()
}

function exportIcons(variant, names, out) {
  execFileSync(process.execPath, [
    'styles/line/export.mjs', '--only', names.join(','), '--stroke', stroke,
    '--variant', variant, '--color', color, '--out', out,
  ], { cwd: upstream, stdio: 'inherit' })
}

try {
  execFileSync('git', [
    'clone', '--filter=blob:none', '--no-checkout', '--single-branch',
    '--depth=1', '--branch', tag, repository, upstream,
  ], { stdio: 'inherit' })
  if (git('rev-parse', 'HEAD') !== commit) throw new Error(`Unexpected commit for ${tag}`)
  git('sparse-checkout', 'set', 'icons-line', 'styles/line')
  git('checkout', '--detach', commit)

  exportIcons('fill', solid, exports)
  exportIcons('outline', outline, join(exports, 'outline'))

  const { render } = await import(pathToFileURL(join(upstream, 'styles/line/kit.mjs')))
  const { ALL } = await import(pathToFileURL(join(upstream, 'styles/line/icons.mjs')))
  const files = {}, motion = {}
  for (const [variant, names] of [['fill', solid], ['outline', outline]]) {
    for (const name of names) {
      const key = variant === 'fill' ? name : `outline/${name}`
      const file = `${key}.svg`
      const sha256 = createHash('sha256').update(readFileSync(join(exports, file))).digest('hex')
      files[file] = { variant, sha256 }
      const { fx, w } = JSON.parse(readFileSync(join(upstream, 'icons-line', `${name}.json`), 'utf8'))
      // Keep the same exact-stroke paths as the still SVG. The tagged export
      // includes ghost layers and tags the corresponding pieces of masks too.
      const svg = render(ALL[name], { s: Number(stroke), variant, color, id: name, motion: true })
      const snapshot = Object.keys(w).reduce((a, b) => Math.abs(b - stroke) < Math.abs(a - stroke) ? b : a)
      const layers = w[snapshot][variant === 'fill' ? 'f' : 'o'].map(({ key, part, on }) => ({ key, part, on }))
      motion[key] = { fx, layers, svg }
    }
  }

  // This directory contains only generated SVGs. Replace it after both exports succeed.
  rmSync(join(assets, 'svg'), { recursive: true, force: true })
  cpSync(exports, join(assets, 'svg'), { recursive: true })
  copyFileSync(join(upstream, 'LICENSE-ICONS'), join(assets, 'LICENSE-KUBAI-ICONS'))
  writeFileSync(join(assets, 'manifest.json'), JSON.stringify({
    repository, tag, commit, license: 'MIT', style: 'line', stroke: Number(stroke), color, files,
  }, null, 2) + '\n')
  writeFileSync(join(assets, 'motion.json'), JSON.stringify(motion, null, 2) + '\n')
} finally {
  rmSync(temporary, { recursive: true, force: true })
}
