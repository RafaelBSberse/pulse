export type ClickMode = 'all' | 'one' | 'twoFour'

export interface Step { play: boolean; accent: boolean; subdivision: boolean }

/**
 * What to do on one scheduler step.
 * `beat` is 0-based inside the bar, `sub` is 0-based inside the beat.
 *  - all: every beat clicks, beat 1 is accented
 *  - one: only beat 1 clicks ("click only on the one", the plan's Cycle 2 rule)
 *  - twoFour: only beats 2 and 4 click (every even beat for other meters)
 * Subdivision ticks only play in "all" mode; otherwise they would fill the gaps the mode wants silent.
 */
export function stepFor(beat: number, sub: number, mode: ClickMode): Step {
  if (sub > 0) return { play: mode === 'all', accent: false, subdivision: true }
  switch (mode) {
    case 'all':
      return { play: true, accent: beat === 0, subdivision: false }
    case 'one':
      return { play: beat === 0, accent: true, subdivision: false }
    case 'twoFour':
      return { play: beat % 2 === 1, accent: false, subdivision: false }
  }
}
