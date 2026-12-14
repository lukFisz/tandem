// M7: the composer's "⌘↵ sends…" hint showed the Mac glyph on every platform. modKeyLabel picks
// the right one from navigator.platform/userAgent (both are checked since either can be absent
// or spoofed, and neither alone is reliable across browsers).
export function isMac(): boolean {
  try {
    const nav = navigator as Navigator & { userAgentData?: { platform?: string } }
    const platform = nav.platform ?? nav.userAgentData?.platform ?? ''
    const ua = nav.userAgent ?? ''
    return /Mac|iPhone|iPad|iPod/.test(platform) || /Mac OS X|darwin/i.test(ua)
  } catch {
    return false
  }
}

// Enter sends in every text field (composer, comments, variant choice, text notes); Option/Alt+Enter
// or Shift+Enter inserts a new line. ⌘↵/Ctrl↵ still sends. sendKeyLabel/newlineKeyLabel are the
// hints shown next to those fields.
export function sendKeyLabel(): string {
  return '↵'
}

export function newlineKeyLabel(): string {
  return isMac() ? '⌥↵' : 'Alt↵'
}

export function shiftNewlineKeyLabel(): string {
  return isMac() ? '⇧↵' : 'Shift↵'
}

type EnterEvent = {
  key: string
  altKey: boolean
  shiftKey: boolean
  nativeEvent: { isComposing?: boolean }
  currentTarget: HTMLTextAreaElement
  preventDefault(): void
}

// onEnterKey handles Enter in a textarea: plain Enter (or ⌘/Ctrl+Enter) calls send; Alt+Enter inserts
// a new line at the caret (browsers don't reliably do that on their own); Shift+Enter keeps the
// native new line. Enter while an IME is composing is left alone. Returns true if it handled the key.
export function onEnterKey(e: EnterEvent, send: () => void): boolean {
  if (e.key !== 'Enter' || e.nativeEvent.isComposing) return false
  if (e.shiftKey) return true
  e.preventDefault()
  if (e.altKey) insertNewline(e.currentTarget)
  else send()
  return true
}

// insertNewline types a "\n" at the caret so it lands in the undo stack and fires an input event
// (React's onChange); where execCommand is missing (jsdom) it edits the value and fires input itself.
function insertNewline(el: HTMLTextAreaElement) {
  const ok = typeof document.execCommand === 'function' && document.execCommand('insertText', false, '\n')
  if (ok) return
  el.setRangeText('\n', el.selectionStart, el.selectionEnd, 'end')
  el.dispatchEvent(new Event('input', { bubbles: true }))
}
