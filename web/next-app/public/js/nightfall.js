// Apply the saved preference before any scene or speech control appears.
try {
  if (localStorage.getItem('mathua_nightfall_quiet') === '1') {
    document.documentElement.dataset.nightfallQuiet = 'true'
  }
} catch { /* A private session can still change quiet mode for this visit. */ }
