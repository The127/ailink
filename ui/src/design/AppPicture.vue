<script setup lang="ts">
import { onBeforeUnmount, onMounted, shallowRef, useTemplateRef } from 'vue'
import AppButton from './AppButton.vue'
import { useObjectUrl } from './useObjectUrl'

// The text is what a screen reader says. The description shows if the image can't.
const props = defineProps<{ text: string; description?: string; load: (signal: AbortSignal) => Promise<Blob> }>()

const content = shallowRef<Blob>()
const failed = shallowRef(false)
const url = useObjectUrl(content)

const loading = new AbortController()
async function loadContent() {
  failed.value = false
  try {
    content.value = await props.load(loading.signal)
  } catch {
    failed.value = !loading.signal.aborted
  }
}

// A page can hold hundreds of megabytes of images, so each one loads only when the
// reader gets near it.
const frame = useTemplateRef('frame')
const nearby = new IntersectionObserver(
  (entries) => {
    if (!entries.some((entry) => entry.isIntersecting)) return
    nearby.disconnect()
    void loadContent()
  },
  { rootMargin: '600px' },
)
onMounted(() => nearby.observe(frame.value!))
onBeforeUnmount(() => {
  nearby.disconnect()
  loading.abort()
})
</script>

<template>
  <!-- It has one size for every image, so that the page doesn't move when one arrives. -->
  <div ref="frame" class="frame">
    <a v-if="url && !failed" :href="url" target="_blank" rel="noopener"><img :src="url" :alt="text" @error="failed = true"></a>
    <p v-else-if="failed">Can't show the image. {{ description }} <AppButton look="link" @click="loadContent">Try again</AppButton></p>
    <p v-else>Loading image</p>
  </div>
</template>

<style scoped>
.frame { width: 320px; max-width: 100%; height: 200px; overflow: hidden; border: 1px solid var(--rule); border-radius: var(--radius); background: var(--well); }
a { display: block; height: 100%; outline-offset: -2px; }
img { display: block; width: 100%; height: 100%; object-fit: scale-down; }
p { max-height: 100%; margin: 0; padding: var(--space-medium); overflow: auto; color: var(--faded); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
