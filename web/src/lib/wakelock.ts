/** Keeps the screen on while practicing. Re-acquires after the tab comes back, as the browser releases it when hidden. */
let sentinel: WakeLockSentinel | null = null
let wanted = false

async function acquire() {
  try {
    if (wanted && 'wakeLock' in navigator && !sentinel) {
      sentinel = await navigator.wakeLock.request('screen')
      sentinel.addEventListener('release', () => (sentinel = null))
    }
  } catch {
    sentinel = null // denied (battery saver): practice still works
  }
}

if (typeof document !== 'undefined') {
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') void acquire()
  })
}

export function keepAwake(on: boolean) {
  wanted = on
  if (on) void acquire()
  else {
    void sentinel?.release()
    sentinel = null
  }
}
