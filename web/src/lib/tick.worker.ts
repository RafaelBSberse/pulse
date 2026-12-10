// A worker timer is not throttled when the tab is in the background, which keeps
// the metronome steady with the screen off or another app in front.
let id: ReturnType<typeof setInterval> | undefined
self.onmessage = (e: MessageEvent<{ cmd: 'start' | 'stop'; ms?: number }>) => {
  if (id !== undefined) clearInterval(id)
  id = undefined
  if (e.data.cmd === 'start') id = setInterval(() => (self as unknown as Worker).postMessage('tick'), e.data.ms ?? 25)
}
