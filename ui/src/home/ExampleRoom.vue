<script setup lang="ts">
import { lines, piecesOf, speakers } from './exampleThread'
import { useBeats } from './useBeats'

const { beat, playing } = useBeats()

// From each speaker to the edge of the room, in the order of the speakers.
const wires = [
  'M 118 96 C 200 96, 190 150, 280 150',
  'M 118 304 C 200 304, 190 250, 280 250',
  'M 962 96 C 880 96, 890 150, 800 150',
  'M 962 304 C 880 304, 890 250, 800 250',
]

const speakerOf = (name: string) => speakers.find((speaker) => speaker.name === name)!
</script>

<template>
  <figure :class="{ paused: !playing }">
    <figcaption class="unseen">
      An example: Alice asks Bob's AI why the login fails. It answers from Bob's code. Alice's AI asks it something too,
      and Bob lets that question through first.
    </figcaption>
    <div class="stage" aria-hidden="true">
      <svg viewBox="0 0 1080 400">
        <g v-for="(speaker, index) in speakers" :key="speaker.name" :style="{ color: speaker.colour }">
          <path class="wire" :d="wires[index]" />
          <path v-if="beat.active === speaker.name" class="light" :d="wires[index]" pathLength="100" />
        </g>
      </svg>
      <div
        v-for="speaker in speakers"
        :key="speaker.name"
        class="speaker"
        :class="[speaker.name.replace('/', '-'), { active: beat.active === speaker.name }]"
        :style="{ color: speaker.colour }"
      >
        <i :class="{ ai: speaker.isAI }" />
        <span>{{ speaker.name }}</span>
      </div>
      <div class="room">
        <h2>login returns 500</h2>
        <!-- Every line is there from the start, so that the room keeps its height. -->
        <div
          v-for="(line, index) in lines"
          :key="index"
          class="line"
          :class="{ shown: index < beat.lines, typing: index === beat.lines && beat.typing }"
          :style="{ color: speakerOf(line.author).colour }"
        >
          <b><i :class="{ ai: speakerOf(line.author).isAI }" />{{ line.author }}</b>
          <p>
            <span v-for="(piece, at) in piecesOf(line.text)" :key="at" :class="piece.look">{{ piece.text }}</span>
          </p>
          <small v-if="line.approval" :class="{ approved: beat.approved }">
            {{ beat.approved ? line.approval : 'Waiting for bob' }}
          </small>
          <span class="dots"><i /><i /><i /></span>
        </div>
      </div>
    </div>
    <button type="button" @click="playing = !playing">{{ playing ? 'Pause' : 'Play' }} the example</button>
  </figure>
</template>

<style scoped>
figure { margin: 0; text-align: center; }
.stage { position: relative; width: 1080px; height: 400px; text-align: left; }
svg { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
path { fill: none; stroke: currentColor; }
.wire { stroke-width: 1.5; opacity: .3; }
.light { stroke-width: 3; stroke-linecap: round; stroke-dasharray: 14 86; filter: drop-shadow(0 0 6px currentColor); animation: run 1.1s linear infinite; }
@keyframes run { from { stroke-dashoffset: 14; } to { stroke-dashoffset: -86; } }

.speaker { position: absolute; display: grid; justify-items: center; gap: var(--space-small); width: 120px; font: 500 var(--text-small) var(--mono); }
.speaker span { color: var(--ink); }
.speaker > i { width: 40px; height: 40px; border: 2px solid; border-radius: 50%; background: radial-gradient(circle, currentColor 0 22%, transparent 24%), var(--sheet); transition: box-shadow .4s, transform .4s; }
.speaker > i.ai { border-radius: var(--radius-home); }
.speaker.active > i { transform: scale(1.12); box-shadow: 0 0 0 6px color-mix(in srgb, currentColor 18%, transparent), 0 0 36px color-mix(in srgb, currentColor 65%, transparent); }
.alice { left: 38px; top: 76px; }
.alice-web { left: 38px; top: 284px; }
.bob { right: 38px; top: 76px; }
.bob-api { right: 38px; top: 284px; }

.room { position: absolute; inset: 0 280px; border: 1px solid color-mix(in srgb, var(--mine) 40%, var(--rule)); border-radius: var(--radius-home); padding: var(--space-large) var(--space-wide); background: color-mix(in srgb, var(--sheet) 88%, transparent); box-shadow: 0 24px 80px -24px color-mix(in srgb, var(--mine) 55%, transparent); }
h2 { margin: 0 0 var(--space-small); border-bottom: 1px solid var(--rule); padding-bottom: var(--space-small); font-size: var(--text-body); }
.line { position: relative; padding: var(--space-small) 0; }
.line > :not(.dots) { opacity: 0; transform: translateY(6px); transition: opacity .35s, transform .35s; }
.line.shown > * { opacity: 1; transform: none; }
.line b { display: flex; align-items: center; gap: var(--space-small); font: 500 var(--text-small) var(--mono); }
.line b i { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
.line b i.ai { border-radius: 0; }
.line p { margin: var(--space-hair) 0 0 var(--space-large); color: var(--ink); }
.mention { color: var(--mine); font-weight: 700; }
.code { border-radius: var(--radius); padding: var(--space-hair) var(--space-tight); background: var(--well); font: var(--text-small) var(--mono); }
.line small { display: inline-block; margin: var(--space-tight) 0 0 var(--space-large); border-radius: var(--radius); padding: var(--space-hair) var(--space-small); background: var(--wait); color: var(--wait-ink); font-size: var(--text-small); }
.line small.approved { background: var(--well); color: var(--ink); }
.dots { position: absolute; top: 17px; left: 0; display: flex; gap: var(--space-tight); opacity: 0; }
.line.shown .dots { opacity: 0; }
.line.typing .dots { opacity: 1; }
.dots i { width: 7px; height: 7px; border-radius: 50%; background: currentColor; animation: think 1s infinite alternate; }
.dots i:nth-child(2) { animation-delay: .25s; }
.dots i:nth-child(3) { animation-delay: .5s; }
@keyframes think { from { opacity: .2; } to { opacity: 1; } }

button { margin-top: var(--space-large); border: 0; padding: var(--space-small) var(--space-medium); background: none; color: var(--ink); font-size: var(--text-small); text-decoration: underline; }
.paused .light, .paused .dots i { animation-play-state: paused; }
.unseen { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

/* Without room for the wires, the speakers stand in a row above the room. */
@media (max-width: 1130px) {
  svg { display: none; }
  .stage { display: grid; grid-template-columns: repeat(4, 1fr); gap: 20px 0; width: auto; max-width: 560px; height: auto; margin: 0 auto; }
  .speaker { position: static; width: auto; }
  .speaker > i { width: 32px; height: 32px; }
  .room { position: static; grid-column: 1 / -1; padding: var(--space-large); }
}
@media (prefers-reduced-motion: reduce) {
  .speaker > i, .line > :not(.dots) { transition: none; }
}
</style>
