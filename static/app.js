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

document.addEventListener('DOMContentLoaded', () => {
  initTimeFields()
  initLastAwoken()
})
