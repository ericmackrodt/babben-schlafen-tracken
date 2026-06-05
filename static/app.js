// Elapsed timer web component — epoch in seconds (UTC), display in local time
class ElapsedTimer extends HTMLElement {
  connectedCallback() {
    const since = parseInt(this.getAttribute('since'), 10) * 1000
    const tick = () => {
      const s = Math.max(0, Math.floor((Date.now() - since) / 1000))
      const h = String(Math.floor(s / 3600)).padStart(2, '0')
      const m = String(Math.floor((s % 3600) / 60)).padStart(2, '0')
      const sec = String(s % 60).padStart(2, '0')
      this.textContent = `${h}:${m}:${sec}`
    }
    tick()
    this._iv = setInterval(tick, 1000)
  }
  disconnectedCallback() { clearInterval(this._iv) }
}
customElements.define('elapsed-timer', ElapsedTimer)

// ── Day bar web component ─────────────────────────────────────────────────────

class DayBar extends HTMLElement {
  connectedCallback() {
    this._render()
    const dayStart = parseInt(this.getAttribute('day-start'), 10)
    const dayEnd = dayStart + 86400
    // Live updates for today's bar (day hasn't ended yet)
    if (Math.floor(Date.now() / 1000) < dayEnd) {
      this._iv = setInterval(() => this._render(), 1000)
    }
  }

  disconnectedCallback() { clearInterval(this._iv) }

  _render() {
    let sleeps = JSON.parse(this.getAttribute('sleeps') || '[]')
    const now = Math.floor(Date.now() / 1000)

    const dayStart = parseInt(this.getAttribute('day-start'), 10)
    const dayEnd = dayStart + 86400
    const cutoff = Math.min(now, dayEnd)

    // Treat everything before last-awoken as a virtual sleep
    const lastAwoken = parseInt(this.getAttribute('last-awoken') || '0', 10)
    if (lastAwoken > 0) {
      sleeps = [{ start: 0, end: lastAwoken }, ...sleeps]
    }

    // Clamp and filter sleeps to this day
    const daySleeps = sleeps
      .map(s => ({ start: Math.max(s.start, dayStart), end: Math.min(s.end ?? now, dayEnd) }))
      .filter(s => s.start < dayEnd && s.end > dayStart && s.start < s.end)
      .sort((a, b) => a.start - b.start)

    const segments = []
    let cursor = dayStart

    for (const s of daySleeps) {
      if (s.start > cursor) segments.push({ type: 'awake', start: cursor, end: s.start })
      segments.push({ type: 'sleep', start: s.start, end: s.end })
      cursor = s.end
    }
    if (cursor < cutoff) segments.push({ type: 'awake', start: cursor, end: cutoff })
    if (cutoff < dayEnd)  segments.push({ type: 'remainder', start: cutoff, end: dayEnd })

    const total = dayEnd - dayStart
    const color = { awake: '#fbbf24', sleep: '#6366f1', remainder: 'rgba(128,128,128,0.25)' }

    const stops = []
    for (const seg of segments) {
      const s = ((seg.start - dayStart) / total * 100).toFixed(3)
      const e = ((seg.end   - dayStart) / total * 100).toFixed(3)
      stops.push(`${color[seg.type]} ${s}%`, `${color[seg.type]} ${e}%`)
    }

    this.style.background = stops.length
      ? `linear-gradient(to right, ${stops.join(', ')})`
      : color.remainder
  }
}
customElements.define('day-bar', DayBar)

// ── Time fields: epoch → local time input, local time input → epoch ──────────

function initTimeFields() {
  document.querySelectorAll('.time-field[data-epoch]').forEach(el => {
    const epoch = parseInt(el.dataset.epoch, 10)
    const timeInput = el.querySelector('.time-input')
    const hiddenInput = document.getElementById(el.dataset.epochInput)

    // Init display value from UTC epoch → local HH:MM
    const d = new Date(epoch * 1000)
    timeInput.value = String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0')

    timeInput.addEventListener('change', () => {
      const [h, m] = timeInput.value.split(':').map(Number)
      const nd = new Date(epoch * 1000)
      nd.setHours(h, m, 0, 0)  // always zero seconds on edit
      hiddenInput.value = Math.floor(nd.getTime() / 1000)
    })
  })
}

// ── Setup: datetime-local → UTC epoch ────────────────────────────────────────

function initLastAwoken() {
  const dtInput = document.getElementById('last_awoken_dt')
  const epochInput = document.getElementById('last_awoken')
  if (!dtInput || !epochInput) return
  dtInput.addEventListener('change', () => {
    if (dtInput.value) {
      epochInput.value = Math.floor(new Date(dtInput.value).getTime() / 1000)
    } else {
      epochInput.value = ''
    }
  })
}

function initEditValidation() {
  const form = document.querySelector('.edit-form')
  if (!form) return
  const errorEl = document.getElementById('form-error')

  function showError(msg) {
    errorEl.textContent = msg
    errorEl.style.display = ''
    errorEl.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
  }

  form.addEventListener('submit', e => {
    errorEl.style.display = 'none'

    const minStart = parseInt(form.dataset.minStart || '0', 10)
    const newStart = parseInt(document.getElementById('start_epoch').value, 10)
    if (minStart > 0 && newStart < minStart) {
      e.preventDefault()
      const minLocal = new Date(minStart * 1000)
      const hh = String(minLocal.getHours()).padStart(2, '0')
      const mm = String(minLocal.getMinutes()).padStart(2, '0')
      showError(`Start time cannot be before ${hh}:${mm}`)
      return
    }

    const endInput = document.getElementById('end_epoch')
    if (endInput && endInput.value && endInput.value !== '0') {
      const newEnd = parseInt(endInput.value, 10)
      if (newEnd > Math.floor(Date.now() / 1000)) {
        e.preventDefault()
        showError('End time cannot be in the future')
      }
    }
  })
}

document.addEventListener('DOMContentLoaded', () => {
  initTimeFields()
  initLastAwoken()
  initEditValidation()
})
