<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'

const spacing = 30
const reach = 150
// How much of its light a dot keeps after a sixtieth of a second.
const afterglow = 0.95

interface Dot {
  x: number
  y: number
  light: number
}

const canvas = useTemplateRef<HTMLCanvasElement>('canvas')
const palette = useTemplateRef<HTMLElement>('palette')

let dots: Dot[] = []
let columns = 0
let pointer: { x: number; y: number } | undefined
let frame = 0
let drawnAt = 0

function layOut() {
  const { clientWidth: width, clientHeight: height } = canvas.value!
  canvas.value!.width = width * devicePixelRatio
  canvas.value!.height = height * devicePixelRatio
  columns = Math.ceil(width / spacing) + 1
  const rows = Math.ceil(height / spacing) + 1
  dots = Array.from({ length: columns * rows }, (_, index) => ({
    x: (index % columns) * spacing,
    y: Math.floor(index / columns) * spacing,
    light: 0,
  }))
  draw()
}

function fade(milliseconds: number) {
  const kept = afterglow ** (milliseconds / (1000 / 60))
  for (const dot of dots) {
    const distance = pointer ? Math.hypot(dot.x - pointer.x, dot.y - pointer.y) : Infinity
    const lit = Math.max(0, 1 - distance / reach)
    dot.light = Math.max(lit, dot.light * kept)
    if (dot.light < 0.01) dot.light = 0
  }
}

// Lit dots make room for the pointer.
function placeOf(dot: Dot) {
  if (!pointer || !dot.light) return dot
  const distance = Math.hypot(dot.x - pointer.x, dot.y - pointer.y) || 1
  const push = 14 * Math.max(0, 1 - distance / reach)
  return { x: dot.x + ((dot.x - pointer.x) / distance) * push, y: dot.y + ((dot.y - pointer.y) / distance) * push }
}

function draw() {
  const context = canvas.value!.getContext('2d')
  if (!context) return
  const { clientWidth: width, clientHeight: height } = canvas.value!
  context.setTransform(devicePixelRatio, 0, 0, devicePixelRatio, 0, 0)
  context.clearRect(0, 0, width, height)

  // A canvas can't read the design's variables, but it can read a color they give an element.
  // Read each time, because the theme can change.
  const [resting, ...lights] = [...palette.value!.children].map((swatch) => getComputedStyle(swatch).color)
  const glow = context.createLinearGradient(0, 0, width, 0)
  lights.forEach((color, index) => glow.addColorStop(index / (lights.length - 1), color))

  context.fillStyle = resting
  context.globalAlpha = 0.3
  for (const dot of dots) if (!dot.light) context.fillRect(dot.x - 1, dot.y - 1, 2, 2)

  context.fillStyle = glow
  context.strokeStyle = glow
  dots.forEach((dot, index) => {
    if (!dot.light) return
    const place = placeOf(dot)
    const besides = (index + 1) % columns ? dots[index + 1] : undefined
    for (const neighbour of [besides, dots[index + columns]]) {
      if (!neighbour?.light) continue
      const end = placeOf(neighbour)
      context.globalAlpha = Math.min(dot.light, neighbour.light) * 0.6
      context.beginPath()
      context.moveTo(place.x, place.y)
      context.lineTo(end.x, end.y)
      context.stroke()
    }
    const radius = 1 + dot.light * 2.5
    context.globalAlpha = 0.3 + dot.light * 0.7
    context.beginPath()
    // Round and square, like the people and the AIs in a room.
    if (index % 3) context.arc(place.x, place.y, radius, 0, 2 * Math.PI)
    else context.rect(place.x - radius, place.y - radius, 2 * radius, 2 * radius)
    context.fill()
  })
}

function step(now: number) {
  fade(Math.min(now - drawnAt, 50))
  drawnAt = now
  draw()
  // While the pointer rests, nothing changes once its trail has faded.
  const fading = dots.some((dot) => dot.light && (!pointer || Math.hypot(dot.x - pointer.x, dot.y - pointer.y) > reach))
  frame = fading ? requestAnimationFrame(step) : 0
}

function wake() {
  if (frame) return
  drawnAt = performance.now()
  frame = requestAnimationFrame(step)
}

function follow(event: PointerEvent) {
  if (event.pointerType === 'touch') return
  const { left, top } = canvas.value!.getBoundingClientRect()
  pointer = { x: event.clientX - left, y: event.clientY - top }
  wake()
}

function leave() {
  pointer = undefined
  wake()
}

const resized = new ResizeObserver(layOut)

onMounted(() => {
  resized.observe(canvas.value!)
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
  window.addEventListener('pointermove', follow)
  document.documentElement.addEventListener('pointerleave', leave)
})

onBeforeUnmount(() => {
  resized.disconnect()
  cancelAnimationFrame(frame)
  window.removeEventListener('pointermove', follow)
  document.documentElement.removeEventListener('pointerleave', leave)
})
</script>

<template>
  <div class="field" aria-hidden="true">
    <canvas ref="canvas" />
    <div ref="palette" hidden>
      <i class="faded" />
      <i class="person-3" />
      <i class="mine" />
      <i class="person-4" />
      <i class="person-1" />
    </div>
  </div>
</template>

<style scoped>
.field { position: absolute; inset: 0; z-index: -1; pointer-events: none; }
canvas { width: 100%; height: 100%; }
.faded { color: var(--faded); }
.person-3 { color: var(--person-3); }
.mine { color: var(--mine); }
.person-4 { color: var(--person-4); }
.person-1 { color: var(--person-1); }
</style>
