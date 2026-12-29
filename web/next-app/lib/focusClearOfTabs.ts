// Focus the control that advances to the next question, clear of the floating tab bar.
//
// The answer hosts used `autoFocus` on Next. Focus scrolls an element into view only when
// its border box is outside the viewport, and it ignores `scroll-margin` when deciding
// that. On a 320x568 phone Next was fully on screen but under the tab bar's chevron
// toggle, so nothing scrolled and the tap meant for Next landed on "Hide navigation".
// `scrollIntoView` measures the box expanded by `scroll-margin`, which `.clear-of-tabs`
// sets below lg (app/globals.css), so it moves Next up when it is too close to the bar.
//
// Pass as a callback ref. It is a stable module function, so React calls it once on
// mount and once with null on unmount.
export function focusClearOfTabs(el: HTMLElement | null): void {
  if (!el) return
  el.focus({ preventScroll: true })
  // jsdom does not implement scrollIntoView.
  el.scrollIntoView?.({ block: 'nearest' })
}

// A check can stop before submission. Bring the reason into view without
// taking keyboard focus from the learner's answer. Stable refs only run on
// mount, so edits and countdown ticks cannot keep pulling the page back.
export function revealAnswerNotice(el: HTMLElement | null): void {
  el?.scrollIntoView?.({ block: 'nearest', behavior: 'instant' })
}

// When a model and input cannot fit together, start at the question.
// A new section also has a prediction to read before entering an answer.
export function startAtQuestion(card: HTMLElement | null, introduction?: HTMLElement | null): boolean {
  if (!card) return false
  const root = getComputedStyle(document.documentElement)
  const viewport = window.visualViewport?.height ?? window.innerHeight
  const padding = (parseFloat(root.scrollPaddingTop) || 0) + (parseFloat(root.scrollPaddingBottom) || 0)
  const margin = parseFloat(getComputedStyle(card).scrollMarginBottom) || 0
  if (!introduction && card.getBoundingClientRect().height <= viewport - padding - margin) return false
  const top = introduction ?? card
  if (card.contains(document.activeElement) || top.contains(document.activeElement)) return true
  top.focus({ preventScroll: true })
  top.scrollIntoView?.({ block: 'start', behavior: 'instant' })
  return true
}
