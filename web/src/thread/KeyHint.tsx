import { newlineKeyLabel, sendKeyLabel, shiftNewlineKeyLabel } from './platform'

// KeyHint is the "↵ send · ⌥↵ / ⇧↵ new line" hint shown next to every text field that sends on Enter.
export function KeyHint({ action = 'send', className = 'key-hint' }: { action?: string; className?: string }) {
  return (
    <span className={className}>
      <kbd>{sendKeyLabel()}</kbd> {action}
      <span className="key-hint-sep" aria-hidden="true">
        ·
      </span>
      <kbd>{newlineKeyLabel()}</kbd>
      <span aria-hidden="true">/</span>
      <kbd>{shiftNewlineKeyLabel()}</kbd> new line
    </span>
  )
}
