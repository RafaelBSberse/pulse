"""English translations layered over the pt-BR pack.

Keys are dotted paths into the pack (list indexes are numbers). Anything that
is not listed here falls back to pt-BR in the app.
"""

O = {}


def put(path, en):
    O[path] = {"en": en}


# pillars -------------------------------------------------------------------
for i, (n, t, w) in enumerate([
    ("Tempo and groove", "Metronome, subdivisions, locking in with drums and bass, tempo changes",
     "It is the job of a rhythm guitarist: holding the band's time"),
    ("Right hand", "Downpicking, alternate picking, strumming, arpeggios, muting, dynamics",
     "It defines the sound and the energy of every song"),
    ("Left hand and chords", "Power chords, open chords, barre chords, 7th, sus and add9 chords, changes, slurs",
     "The set runs from hardcore to pop-rock and needs many chord types"),
    ("Ear and practical theory", "Tuning by ear, intervals, harmonized scale, capo and transposition, learning songs by ear",
     "You learn repertoire faster and find the right key for your voice"),
    ("Voice", "Breathing and support, pitch, range, diction, sung and screamed voice, dynamics, backing vocals",
     "The voice is half of your job in the band"),
    ("Coordination and stage", "Singing with guitar, dissociation, endurance, tones and pedals, show simulation",
     "It puts everything together on stage"),
]):
    put("pillars.%d.name" % i, n)
    put("pillars.%d.trains" % i, t)
    put("pillars.%d.why" % i, w)

# cycles --------------------------------------------------------------------
put("cycles.0.theme", "Tempo, clean chords and stamina")
put("cycles.1.theme", "Variety, coordination and locking in")
put("cycles.2.theme", "Endurance and the show")
put("cycles.0.milestone", "4 open chords changed every bar at 100 BPM with no noise; steady strumming for 3 min at 100 BPM; 1 song sung with guitar at 80% of the tempo")
put("cycles.1.milestone", "Clean arpeggio at 80 BPM; clean tempo shift; 3 full songs, voice and guitar, at 100% with backing drums")
put("cycles.2.milestone", "Full set without stopping, scoring 36 of 45 on the checklist")

# metronome -----------------------------------------------------------------
for i, s in enumerate([
    "Start every exercise at about 70% of the week's target BPM.",
    "Go up 5 BPM after 3 clean repetitions in a row. \"Clean\" means: right rhythm, even note volume and no stray string noise.",
    "If you miss twice in a row, go down 10 BPM and rebuild. Speed that only happens once does not count.",
    "For each technique, start with 5 minutes of cleanup (5 to 10 BPM below your ceiling, listening to every note) and only then push the BPM.",
    "From Cycle 2, set the metronome to click only on beat 1 (or on beats 2 and 4). Playing in the \"hole\" of the click builds the internal clock your drummer expects from the rhythm guitar.",
]):
    put("metronome.rules.%d" % i, s)

# routine -------------------------------------------------------------------
for i, (t, d) in enumerate([
    ("Hand and voice warm-up", "Hands 5 min, voice 5 min (details below)"),
    ("Rhythm guitar technique", "Focus of the day from the weekly rotation (tempo and right hand, chords, ear, locking in), always with the metronome"),
    ("Vocal technique", "Breathing and support, articulation, work on song passages, at practice volume"),
    ("Voice and guitar together", "Coordination ladder and dissociation exercises"),
    ("Repertoire", "Learn and close songs with the 4-step method and attack the hard spots on the song cards"),
    ("Log", "Notebook: BPM reached, tomorrow's priority and how the voice feels from 0 to 10"),
]):
    put("routine.standard.%d.title" % i, t)
    put("routine.standard.%d.desc" % i, d)
put("routine.shortDayNote", "If you only have 45 minutes, do the warm-up, block 2 and block 4, and push the repertoire to the next day. Never cut the warm-up.")
for i, (t, d) in enumerate([
    ("Warm-up", "The same as always"),
    ("Technical maintenance", "One exercise from each pillar in rotation: strumming or downpicking in 3-minute rounds at 90% of the fastest tempo in the set, one chord change, one dead stop and one tune-by-ear check"),
    ("Voice", "Support and recovery (pulsed \"ssss\", lip trills)"),
    ("Set block", "Rounds of songs back to back, at level 5 (details in each week)"),
    ("Log", "A 0 to 10 score for grip and voice, and the points where things dropped"),
]):
    put("routine.setPhase.%d.title" % i, t)
    put("routine.setPhase.%d.desc" % i, d)

# warm-up -------------------------------------------------------------------
for i, s in enumerate([
    "Gently stretch wrists and fingers, 30 seconds each side, without forcing.",
    "2 minutes of relaxed alternate picking on open strings at 60 to 80 BPM.",
    "1 minute of slow left-hand \"spider\" on the first 4 frets at 60 BPM.",
    "1 minute of light downpicking at 100 BPM, just to loosen the wrist.",
]):
    put("warmup.hands.%d" % i, s)
for i, s in enumerate([
    "Breathing: inhale for 4 counts and release on \"ssss\" for 8 counts, 3 times.",
    "Lip trills sliding from low to high, 1 minute.",
    "Humming with the mouth closed (\"mmm\") on comfortable notes, 1 minute.",
    "Projected speech growing gradually from 30% to 60% volume. Only then use your working voice.",
]):
    put("warmup.voice.%d" % i, s)

# rotation ------------------------------------------------------------------
for i, (g, v) in enumerate([
    ("Tempo and right hand: subdivisions, downpicking and alternate picking, strumming, dynamics", "Breathing and support"),
    ("Left hand and chords: power chords, open chords, barre chords, changes, muting", "Pitch and key"),
    ("Applied right hand: arpeggios, strumming with ghost strums, muting and palm mute", "Diction and articulation"),
    ("Ear and practical theory: take a passage by ear, harmonized scale, tune by ear", "Vocal dynamics and sung voice (careful with screaming)"),
    ("Groove and locking in: backing drums, tempo changes, breaks", "Short endurance and backing vocals"),
    ("Band rehearsal and review ritual", "Rehearsal voice"),
    ("Full rest for voice and hands", "Rest"),
]):
    put("rotation.%d.guitar" % i, g)
    put("rotation.%d.voice" % i, v)

# ladder --------------------------------------------------------------------
for i, (g, v, t, vol) in enumerate([
    ("Loop of 1 to 2 bars, palm-muted eighth notes", "None (just check that the hand is automatic)", "100%", "Practice"),
    ("Same loop", "Count \"1-2-3-4\", then speak lyric phrases with no melody, one syllable per beat", "70%", "Practice"),
    ("Real riff of the song", "Lyrics spoken in the real rhythm of the words", "70%", "Practice"),
    ("Real riff", "Sung or screamed, at practice volume", "70 to 85%", "About 60% of show volume"),
    ("Real riff", "Sung or screamed", "100%", "About 60% of show volume"),
    ("Whole song", "Show intensity", "100%", "Rehearsal or show"),
]):
    put("ladder.levels.%d.guitar" % i, g)
    put("ladder.levels.%d.voice" % i, v)
    put("ladder.levels.%d.tempo" % i, t)
    put("ladder.levels.%d.volume" % i, vol)
put("ladder.rule", "Go up a level after 3 passes in a row without stopping and without the hand changing its sound. If you get lost, go down one level on the same song and only return once the hand is automatic.")
put("dissociation.intro", "Do the exercises with the hand playing palm-muted eighth notes on an open string, metronome at 80 BPM, tapping your foot on the beats. Foot, hand and voice are three independent layers. Each exercise lasts 2 minutes, and you only move on after 3 clean passes.")
put("dissociation.tail", "From 70 to 80 BPM, go up 5 at a time to the tempo of your songs, using the 3-of-3 rule.")
for i, (t, d) in enumerate([
    ("Voice on the beats", "Say \"1, 2, 3, 4\" with the foot, with the hand in eighth notes."),
    ("Voice only on beats 2 and 4", "Say \"pa\" on those beats (the snare position), silent on the others."),
    ("Voice on the off-beat", "Say \"and\" only on the \"and\" of each beat (1 and 2 and 3 and 4 and)."),
    ("Anticipated voice", "Speak a 4-syllable phrase starting on the \"and\" of beat 4 so it lands on beat 1. It is the \"before the 1\" entrance that is common in punk."),
    ("Voice in sixteenth notes", "Say \"ta-ka-ta-ka\" (4 syllables per beat) with the hand in eighth notes, as in fast verses."),
    ("Different hand pattern", "Switch the hand to the gallop (an eighth and two sixteenths) and then to a syncopated riff, keeping the voice straight, then reverse."),
]):
    put("dissociation.exercises.%d.title" % i, t)
    put("dissociation.exercises.%d.desc" % i, d)

# weeks ---------------------------------------------------------------------
for i, t in enumerate([
    "Diagnosis and tempo", "Right hand and basic changes", "Cleanliness and dynamics", "Cycle 1 test",
    "Color chords and arpeggios", "Advanced rhythm and tempo changes", "Locking in with the rhythm section", "Cycle 2 test",
    "15-minute endurance", "25-minute endurance", "Show simulation 1", "Show simulation 2 and polish",
]):
    put("weeks.%d.title" % i, t)
for i, t in enumerate([
    "Steady strumming for 3 min at 90 BPM; song cards with BPM",
    "Em–Am–C–G changes at 90 BPM; downpicking at 125 BPM",
    "5 dead stops in a row; clean F barre chord",
    "Cycle 1 test",
    "4-chord arpeggio at 80 BPM; dissociation 2",
    "Clean tempo shift; dissociation 5",
    "8 of 10 attacks on the kick",
    "Cycle 2 test",
    "5 songs in a row without stopping",
    "8 songs in a row without stopping",
    "Simulation 1 (32 of 45)",
    "Simulation 2 (36 of 45)",
]):
    put("weeks.%d.shortMilestone" % i, t)
put("weeks.0.milestone", "Steady strumming for 3 min at 90 BPM; complete song cards with BPM; record rehearsal and fill in the checklist (baseline).")
put("weeks.1.milestone", "Em–Am–C–G change every bar at 90 BPM with no noise; downpicking in eighth notes at 125 BPM for 1 min with a loose wrist and no pain.")
put("weeks.2.milestone", "5 dead stops in a row with no noise; 3 dynamic levels audible in the recording; F barre clean in 4 of 5 tries.")

# review --------------------------------------------------------------------
for i, (n, o) in enumerate([
    ("Vocal pitch", "Do you start and end on pitch? Do you slide at the end of phrases?"),
    ("Guitar tuning", "Is it the same at the start and at the end of rehearsal?"),
    ("Timing and lock-in", "Do you rush, drag or sit ahead of the kick?"),
    ("Breath", "In which song and phrase did you run out of air?"),
    ("Right-hand consistency", "Are palm mute and volume the same from start to end of the song?"),
    ("Cleanliness and muting", "String noise, clean dead stops?"),
    ("Position changes", "Do they land on time without looking at the hand?"),
    ("Dynamics", "Can you hear the contrast between verse and chorus?"),
    ("Voice and guitar coordination", "Did you lose an entrance or the riff while singing?"),
]):
    put("review.items.%d.name" % i, n)
    put("review.items.%d.observe" % i, o)
put("review.scaleHint", "Give 1 for \"very unstable\", 3 for \"wobbles\" and 5 for \"solid from start to finish\".")
put("review.priorities", "Take the two lowest-scoring items and turn each into an exercise in block 2 or 3 next week (for example, a low breath score becomes 5 minutes of pulsed \"ssss\"; a low consistency score becomes more clean palm-mute rounds). Never pick more than 2: a long list turns into a list of blame.")

# thematic cycles -----------------------------------------------------------
for i, (t, c) in enumerate([
    ("Advanced rhythm and groove", "Syncopation and triplets, shuffle, playing along with reference songs and locking in with drums at varied tempos"),
    ("Chords and harmony", "Barre chords across the whole neck, 7th and color chords, harmonized scale, capo and transposition"),
    ("Voice", "Range, falsetto and harmony vocals, safe screaming with a teacher, vocal dynamics"),
    ("Ear", "Learning whole songs by ear, intervals, tuning by ear, one new song a month by ear only"),
    ("Speed and endurance", "Downpicking, sixteenth-note alternate picking, palm mute and longer set rounds"),
    ("Writing and arranging", "Writing riffs and progressions, lyrics and melody, bringing one idea a month to rehearsal"),
]):
    put("thematicCycles.%d.theme" % i, t)
    put("thematicCycles.%d.content" % i, c)

# care ----------------------------------------------------------------------
for i, s in enumerate([
    "Always warm up. Never go straight into screaming cold; the session warm-up block covers this.",
    "Hydration. Water throughout the day, not just while practicing. Avoid alcohol and cigarettes on heavy training days and sleep well.",
    "Practice volume. Practice voice at about 60% of show volume. Full volume only in band rehearsals and simulations.",
    "Rest. One day a week without singing (Sunday). After rehearsal and simulations, 24 hours of light voice use.",
    "No throat clearing. It hurts the vocal folds; swallow water or cough gently.",
    "Hear yourself in rehearsal. If you cannot hear yourself you tend to force. Aim the amp at you, use a monitor and protect your ears with musician earplugs.",
]):
    put("care.rules.%d" % i, s)
for i, s in enumerate([
    "Stop right away if you feel pain or burning in the throat, the voice breaks or disappears mid-phrase, or hoarseness gets worse during the session.",
    "See an ENT doctor or speech therapist if hoarseness lasts more than 2 weeks, speaking hurts, you permanently lose high notes, your voice breaks repeatedly, or there is any blood in your saliva after singing.",
    "If you scream or use a raspy voice: take 1 or 2 lessons with a singing teacher or speech therapist who works with distorted voice. I cannot hear whether you are straining your throat, and a professional can sort that out in one session.",
]):
    put("care.alerts.%d" % i, s)
for i, s in enumerate([
    "Record a test video of the 6 pillars, always with the same script.",
    "Fill in the levels table and mark what went up.",
    "Choose 1 emphasis pillar for the next quarter and 1 new technique to learn.",
    "Learn one song outside your style each month, with a different rhythm or sound from what you already play, to widen the repertoire.",
    "Take 1 lesson per quarter with a guitar teacher and another with a singing teacher: an outside eye catches habits you cannot hear.",
]):
    put("quarterlyRitual.%d" % i, s)
