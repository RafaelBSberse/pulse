# Content pack

The app does not contain a training plan. It reads a JSON *content pack* and builds everything (today's session, the plan, the library, the song method, the review checklist, the metronome rules) from it. The pack that ships in the binary is `internal/pack/data/rhythm-guitar-voice.json`; point `PULSO_PACK` at another file to use your own.

> The bundled pack is a generic plan for rhythm guitar and voice. It contains no setlist: songs are user data, added by hand in the app (`PUT /api/songs/{id}`) and kept in `pulso.json`, not in the pack.

## Shape (schema 1)

Every human-readable string is a localized object: `{"pt-BR": "...", "en": "..."}`. A missing language falls back to `pt-BR`, so the first key must always be present. The TypeScript description is in [`web/src/types.ts`](../web/src/types.ts).

| Key | Used for |
|---|---|
| `schema`, `id`, `version`, `title` | Identity. `schema` must be `1` |
| `pillars`, `cycles`, `planNote`, `cycleIntros` | The plan overview |
| `weeks[]` | One entry per week, numbered `1..n` in order: `title`, `intro`, `pillars[]`, `extras[]`, `milestone`, `goal`, `criteria[]`, `shortMilestone`, `cycle` |
| `thematicCycles[]` | Blocks of 4 weeks that follow the last week |
| `routine.standard[]` | The daily blocks `{id, minutes, title, desc}`; the block with id `log` is the closing form |
| `routine.setPhase[]`, `routine.setPhaseFromWeek` | Routine used from that week on |
| `routine.shortDayNote` | Text for the short day |
| `rotation[7]` | Day `1..7` (Monday is 1): `guitar`, `voice`, and `rest: true` for rest days |
| `warmup`, `ladder`, `dissociation`, `lost`, `care`, `catalog`, `fundamentals`, `hardSpots`, `timbres` | Library content |
| `metronome` | `startPercent`, `stepBpm`, `cleanToAdvance`, `errorsToDrop`, `dropBpm`, `clickOnOneFromCycle`, `rules[]` |
| `practiceRules` | `interleaveMinutes` `[min, max]` for the "switch exercise" cue, `microRestSeconds` |
| `songMethod` | The 4-step method shown on the Songs screen |
| `review` | `items[] {id, name, observe}`, `scale {min, max}`, `maxTotal`, `thresholds {sim1, sim2}`, texts |
| `quarterlyRitual` | Checklist shown on the review page |

The server validates the parts it relies on and refuses to start on a broken pack: schema, weeks numbered in order, seven rotation days, routine blocks with minutes, unique song ids with durations, a review scale where `maxTotal` equals items times the scale maximum, and sane metronome rules. Review scores and song ids sent by the app are checked against the pack.

Exercise keys used for BPM records are a slug of each catalog entry's `pt-BR` name, so renaming an entry starts its record from zero.

## Rebuilding the bundled pack

`tools/docpack/build_pack.py` converts the markdown export of the plan document (`tools/docpack/source.md`) into the pack, and `tools/docpack/en_overlay.py` adds the English strings:

```sh
make pack
```
