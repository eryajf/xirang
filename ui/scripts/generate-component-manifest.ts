import { createHash } from 'node:crypto'
import { readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs'
import { dirname, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const viewsRoot = join(root, 'src/views')
const output = join(root, 'component-manifest.json')
const publicOutput = join(root, 'public/component-manifest.json')
const checkOnly = process.argv.includes('--check')

function walk(directory: string): string[] {
  return readdirSync(directory)
    .flatMap((entry) => {
      const path = join(directory, entry)
      return statSync(path).isDirectory() ? walk(path) : [path]
    })
    .filter((path) => path.endsWith('.vue'))
}

function canonicalKey(path: string): string {
  const viewPath = relative(viewsRoot, path)
    .split(sep)
    .join('/')
    .replace(/\.vue$/, '')
  return `/${viewPath.replace(/\/index$/, '')}`
}

const components = Object.fromEntries(
  walk(viewsRoot)
    .map((path) => [
      canonicalKey(path),
      `src/views/${relative(viewsRoot, path).split(sep).join('/')}`
    ])
    .sort(([left], [right]) => left.localeCompare(right))
)

const foldedKeys = Object.keys(components).map((key) => key.toLowerCase())
if (new Set(foldedKeys).size !== foldedKeys.length) {
  throw new Error('Component manifest contains duplicate or case-conflicting keys')
}

const hash = createHash('sha256').update(JSON.stringify(components)).digest('hex')
const content = `${JSON.stringify({ version: 1, hash, components }, null, 2)}\n`

if (checkOnly) {
  if (readFileSync(output, 'utf8') !== content || readFileSync(publicOutput, 'utf8') !== content) {
    throw new Error('component-manifest.json is out of date; run pnpm routes:manifest')
  }
} else {
  writeFileSync(output, content)
  writeFileSync(publicOutput, content)
}
