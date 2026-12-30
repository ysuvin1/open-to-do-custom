// Focused tests for the OpenTodo web + Android PAPER light/dark theme redesign.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'
import { nativeTokens } from './tokens.mjs'

const ROOT = join(import.meta.dirname, '..')
const read = (p) => readFileSync(join(ROOT, p), 'utf8')

const css = read('web/src/index.css')
const reference = JSON.parse(read('web/src/lib/theme/reference.json'))
const tokens = nativeTokens(css, reference)

test('PAPER Light exact palette matches specification', () => {
  assert.equal(tokens.light.canvas, '#ffffff')
  assert.equal(tokens.light.surface, '#fffffe')
  assert.equal(tokens.light.sunken, '#f9fafb')
  assert.equal(tokens.light.border, '#e5e7eb')
  assert.equal(tokens.light.text, '#111827')
  assert.equal(tokens.light.textStrong, '#111827')
  assert.equal(tokens.light.muted, '#4b5563')
  assert.equal(tokens.light.accent, '#111828')
  assert.equal(tokens.light.onAccent, '#ffffff')
  assert.equal(tokens.light.focus, '#2563eb')
  assert.equal(tokens.light.success, '#15803d')
  assert.equal(tokens.light.warning, '#b45309')
  assert.equal(tokens.light.danger, '#dc2626')
  assert.equal(tokens.light.scrim, '#00000066')
})

test('PAPER Dark exact palette matches specification', () => {
  assert.equal(tokens.dark.canvas, '#1b1d24')
  assert.equal(tokens.dark.surface, '#2d2f38')
  assert.equal(tokens.dark.border, '#3d4250')
  assert.equal(tokens.dark.text, '#f1efe8')
  assert.equal(tokens.dark.textStrong, '#f1efe8')
  assert.equal(tokens.dark.muted, '#b7bac4')
  assert.equal(tokens.dark.accent, '#f4d67a')
  assert.equal(tokens.dark.onAccent, '#1b1d24')
  assert.equal(tokens.dark.focus, '#8db8ff')
  assert.equal(tokens.dark.success, '#7bcf95')
  assert.equal(tokens.dark.warning, '#f0ae55')
  assert.equal(tokens.dark.danger, '#ff8a80')
  assert.equal(tokens.dark.scrim, '#00000066')
})

test('PAPER typography, radii (<20px), spacing, and 150ms motion tokens', () => {
  assert.deepEqual(tokens.type.display, { size: 26, lineHeight: 34, weight: 700, tracking: -0.04 })
  assert.deepEqual(tokens.type.h1, { size: 26, lineHeight: 34, weight: 700, tracking: -0.04 })
  assert.deepEqual(tokens.type.h2, { size: 18, lineHeight: 26, weight: 700, tracking: -0.02 })
  assert.deepEqual(tokens.type.body, { size: 15, lineHeight: 22, weight: 400, tracking: 0 })
  assert.deepEqual(tokens.type.meta, { size: 13, lineHeight: 20, weight: 400, tracking: 0 })
  assert.deepEqual(tokens.type.hint, { size: 12, lineHeight: 16, weight: 400, tracking: 0 })
  for (const [k, v] of Object.entries(tokens.radius)) {
    assert.ok(v < 20, `radius ${k} must be < 20px, got ${v}`)
  }
  assert.equal(tokens.radius.chip, 6)
  assert.equal(tokens.radius.control, 8)
  assert.equal(tokens.radius.card, 10)
  assert.equal(tokens.space['page-gutter'], 20)
  assert.equal(tokens.space['page-section'], 20)
  assert.equal(tokens.size.row, 38)
  assert.equal(tokens.size['hit-target'], 44)
  assert.equal(tokens.duration.ui, 150)
  assert.equal(tokens.duration.emphasis, 150)
  assert.equal(tokens.duration.moment, 150)
  assert.match(css, /"OpenTodo Apple Gothic",\s*"Apple SD Gothic Neo",\s*"OpenTodo Inter"/)
})

test('PAPER SVG geometry: 68x68 title icon, 18x18 rx4 checkbox, and disclosure triangle', () => {
  const titleIcon = read('web/src/ui/PaperTitleIcon.tsx')
  assert.match(titleIcon, /viewBox="0 0 60 60"/)
  assert.match(titleIcon, /strokeWidth="1\.32"/)
  assert.match(titleIcon, /h-\[68px\] w-\[68px\]/)
  assert.match(titleIcon, /ms-\[-10px\]/)

  const marks = read('web/src/ui/PaperMarks.tsx')
  assert.match(marks, /viewBox="0 0 18 18"/)
  assert.match(marks, /rx="4"/)
  assert.match(marks, /d="M5 9\.3L8 12L13 6\.5"/)
  assert.match(marks, /strokeWidth="1\.5"/)
  assert.match(marks, /d="M3 5\.5H15L9 13\.5Z"/)
})

test('Android native kit and resources match PAPER specification', () => {
  const checkKt = read('mobile/android/app/src/main/java/app/opentodo/kit/Check.kt')
  assert.match(checkKt, /const val FILL = "accent"/)
  assert.match(checkKt, /const val MARK = "onAccent"/)
  assert.match(checkKt, /const val CIRCLE = 18f/)
  assert.match(checkKt, /const val CORNER_RADIUS = 4f/)
  assert.match(checkKt, /const val RING_WIDTH = 1\.5f/)
  assert.match(checkKt, /const val TARGET_WIDTH = 44f/)

  const lightXml = read('mobile/android/app/src/main/res/values/colors.xml')
  assert.match(lightXml, /#FFFFFFFF/)
  assert.match(lightXml, /#FF111827/)
  assert.match(lightXml, /#FF111828/)

  const darkXml = read('mobile/android/app/src/main/res/values-night/colors.xml')
  assert.match(darkXml, /#FF1B1D24/)
  assert.match(darkXml, /#FFF1EFE8/)
  assert.match(darkXml, /#FFF4D67A/)
})
