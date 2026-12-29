// A path-mounted service shares the portal origin. Never run inside a frame.
(() => {
  if (window.top !== window || document.getElementById('authdock-return')) return
  const host = document.createElement('div')
  host.id = 'authdock-return'
  const shadow = host.attachShadow({ mode: 'open' })
  const style = document.createElement('style')
  style.textContent = `
    :host {
      all: initial !important;
      position: fixed !important;
      inset: env(safe-area-inset-top,0px) env(safe-area-inset-right,0px)
             env(safe-area-inset-bottom,0px) env(safe-area-inset-left,0px) !important;
      z-index: 2147483647 !important;
      pointer-events: none !important;
    }
    button {
      position: absolute; top: 0; left: 0; width: 40px; height: 40px;
      display: grid; place-items: center; padding: 0; cursor: pointer;
      pointer-events: auto; touch-action: none; user-select: none;
      border: 1px solid #ffffff66; border-radius: 50%;
      background: #123538d9; backdrop-filter: blur(12px);
      box-shadow: 0 2px 10px #001e2540; color: white;
      opacity: .35; transition: opacity .2s, transform .22s ease-out;
    }
    button::before, button::after { content: ""; position: absolute }
    button::before { width: 16px; height: 2px; background: currentColor; border-radius: 2px }
    button::after {
      width: 10px; height: 10px; border: solid currentColor; border-width: 0 0 2px 2px;
      transform: translateX(-2px) rotate(45deg);
    }
    button.active, button:focus-visible { opacity: 1 }
    button:focus-visible { outline: 3px solid #4aaeff; outline-offset: 2px }
    button.dragging { transition: none; cursor: grabbing }
    @media (hover:hover) { button:hover { opacity: 1 } }
    @media (pointer:coarse), (max-width:560px) { button { width: 44px; height: 44px } }
    @media (prefers-reduced-motion:reduce) { button { transition: none } }
  `
  const button = document.createElement('button')
  button.type = 'button'
  button.title = '返回 AuthDock 门户 · 拖动调整位置'
  button.setAttribute('aria-label', '返回 AuthDock 门户')
  shadow.append(style, button)
  document.body.append(host)

  const key = 'authdock.return.position.v1'
  let right = true
  let ratio = 0.65
  try {
    const saved = JSON.parse(localStorage.getItem(key))
    if (saved && typeof saved.right === 'boolean' && saved.y >= 0 && saved.y <= 1 && Number.isFinite(saved.y)) {
      right = saved.right
      ratio = saved.y
    }
  } catch { /* Storage may be disabled. */ }

  const bounds = () => ({
    x: Math.max(0, host.clientWidth - button.offsetWidth - 16),
    y: Math.max(0, host.clientHeight - button.offsetHeight - 16),
  })
  function place(x, y) {
    button.style.transform = 'translate(' + (8 + x) + 'px,' + (8 + y) + 'px)'
  }
  function snap() {
    const limit = bounds()
    place(right ? limit.x : 0, ratio * limit.y)
  }
  let drag = null
  let moved = false
  let timer
  function wake() {
    button.classList.add('active')
    clearTimeout(timer)
    timer = setTimeout(() => button.classList.remove('active'), 2200)
  }
  button.addEventListener('pointerdown', event => {
    if (!event.isPrimary || event.button !== 0) return
    const rect = button.getBoundingClientRect()
    const area = host.getBoundingClientRect()
    moved = false
    drag = { id: event.pointerId, x: event.clientX, y: event.clientY,
      left: rect.left - area.left - 8, top: rect.top - area.top - 8 }
    button.setPointerCapture(event.pointerId)
    wake()
  })
  button.addEventListener('pointermove', event => {
    if (drag?.id !== event.pointerId) return
    const dx = event.clientX - drag.x
    const dy = event.clientY - drag.y
    if (!moved && Math.hypot(dx, dy) < 6) return
    moved = true
    button.classList.add('dragging', 'active')
    clearTimeout(timer)
    const limit = bounds()
    const x = Math.min(limit.x, Math.max(0, drag.left + dx))
    const y = Math.min(limit.y, Math.max(0, drag.top + dy))
    right = x >= limit.x / 2
    ratio = y / (limit.y || 1)
    place(x, y)
  })
  function finish(event) {
    if (drag?.id !== event.pointerId) return
    drag = null
    button.classList.remove('dragging')
    snap()
    wake()
    if (moved) {
      try { localStorage.setItem(key, JSON.stringify({ right, y: ratio })) } catch { /* Optional */ }
    }
  }
  button.addEventListener('pointerup', finish)
  button.addEventListener('pointercancel', finish)
  button.addEventListener('lostpointercapture', finish)
  button.addEventListener('click', event => {
    if (!moved || event.detail === 0) window.location.assign(location.origin + '/')
  })
  window.addEventListener('resize', snap)
  snap()
  wake()
})()
