// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { EditorView } from 'prosemirror-view'
import { TextSelection } from 'prosemirror-state'
import { createState, schema, type EditorHooks } from './richtextEditor'

const ANDROID = 'Mozilla/5.0 (Linux; Android 16; SM-S938N; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/143.0.0.0 Mobile Safari/537.36'
const hooks: EditorHooks = { askLink: () => null, onEscape: () => {}, size: () => 0 }
let view: EditorView | null = null

function open(ua?: string): EditorView {
  if (ua) vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(ua)
  const host = document.body.appendChild(document.createElement('div'))
  const state = createState([], hooks)
  view = new EditorView(host, { state })
  view.dispatch(state.tr.insertText('2026-12-292026-12-28', 1))
  return view
}

afterEach(() => { view?.destroy(); view = null; document.body.innerHTML = ''; vi.restoreAllMocks() })

describe('paragraphs on Android', () => {
  it('draws no <p>: Chrome counts two line breaks after one, the keyboard one', () => {
    const v = open(ANDROID)
    v.dispatch(v.state.tr.split(11))
    expect(v.dom.querySelector('p')).toBeNull()
    expect([...v.dom.querySelectorAll('div.note-p[role=paragraph]')].map((e) => e.textContent)).toEqual(['2026-12-29', '2026-12-28'])
  })

  it('still copies paragraphs as <p>', () => {
    const v = open(ANDROID)
    v.dispatch(v.state.tr.split(11))
    v.dispatch(v.state.tr.setSelection(TextSelection.create(v.state.doc, 1, v.state.doc.content.size - 1)))
    const { dom } = v.serializeForClipboard(v.state.selection.content())
    expect(dom.querySelectorAll('p')).toHaveLength(2)
    expect(dom.querySelector('.note-p')).toBeNull()
  })

  it('keeps <p> everywhere else', () => {
    const v = open()
    expect(v.dom.firstElementChild?.nodeName).toBe('P')
    expect(v.state.doc.firstChild?.type).toBe(schema.nodes.paragraph)
  })
})
