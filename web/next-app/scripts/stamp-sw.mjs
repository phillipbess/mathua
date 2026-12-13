import { copyFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs'

// The service worker's cache name is its version. A static version means every
// deploy ships byte-identical sw.js: the browser sees no update, never installs
// a new worker, and the activate handler that purges old caches never runs. The
// Dockerfile stamps public/sw.js for the Fly image, and the Cloudflare Worker
// deploy uploads the postbuild-stamped out/sw.js, so mathua.com always gets a
// version that changes with the build.
//
// This runs as `postbuild`, after `next build` has copied public/ into out/.
// Only the exported copy is rewritten; the source file stays stampable by the
// Dockerfile without a dirty working tree.
const file = 'out/sw.js'
if (!existsSync(file)) {
  console.log('stamp-sw: no out/sw.js (not a static export); nothing to stamp')
  process.exit(0)
}

const stamp = process.env.SW_VERSION || `v2-${new Date().toISOString().replace(/[-:]/g, '').replace(/\..*/, 'Z')}`
let source = readFileSync(file, 'utf8')
// The localhost build still works without internet access. A failed
// navigation means the local service needs attention. Keep the same worker
// and cache strategy but use its real home URL and a self-contained fallback.
if (process.env.MATHUA_GRADE4 === '1') {
  const homes = "const PRECACHE_URLS = ['/', '/offline']"
  if (!source.includes(homes)) throw new Error('stamp-sw: missing home URLs')
  // A just-activated worker must not populate its new cache from a previous
  // build's HTTP cache on the same loopback port.
  source = source.replace(homes, "const PRECACHE_URLS = ['/learn', '/offline'].map(url => new Request(url, { cache: 'reload' }))")
  copyFileSync(new URL('./nightfall-offline.html', import.meta.url), 'out/offline.html')
}
if (!/const VERSION = '[^']*'/.test(source)) {
  console.error('stamp-sw: VERSION declaration missing from out/sw.js')
  process.exit(1)
}
writeFileSync(file, source.replace(/const VERSION = '[^']*'/, `const VERSION = '${stamp}'`))
console.log(`stamp-sw: ${file} -> ${stamp}`)
