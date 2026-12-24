<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, shallowRef, useTemplateRef } from 'vue'
import { useApi, type Image } from '../api'
import { AppButton } from '../design'
import { useObjectUrl } from './useObjectUrl'

const props = defineProps<{ roomId: string; messageId: string; author: string; image: Image }>()

const api = useApi()
const content = shallowRef<Blob>()
const failed = shallowRef(false)
const url = useObjectUrl(content)
const text = computed(() => props.image.description || `Image by ${props.author}, without a description`)

const loading = new AbortController()
async function load() {
  failed.value = false
  try {
    content.value = await api.image(props.roomId, props.messageId, props.image.id, loading.signal)
  } catch {
    failed.value = !loading.signal.aborted
  }
}

// A long thread can hold hundreds of megabytes of images, so each one loads only
// when the reader gets near it.
const frame = useTemplateRef('frame')
const nearby = new IntersectionObserver(
  (entries) => {
    if (!entries.some((entry) => entry.isIntersecting)) return
    nearby.disconnect()
    void load()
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
  <!-- It has one size for every image, so that the thread doesn't move when one arrives. -->
  <div ref="frame" class="frame">
    <a v-if="url && !failed" :href="url" target="_blank" rel="noopener"><img :src="url" :alt="text" @error="failed = true"></a>
    <p v-else-if="failed">Can't show the image. {{ image.description }} <AppButton look="link" @click="load">Try again</AppButton></p>
    <p v-else>Loading image</p>
  </div>
</template>

<style scoped>
.frame { width: 320px; max-width: 100%; height: 200px; overflow: hidden; border: 1px solid var(--rule); border-radius: var(--radius); background: var(--well); }
a { display: block; height: 100%; outline-offset: -2px; }
img { display: block; width: 100%; height: 100%; object-fit: scale-down; }
p { max-height: 100%; margin: 0; padding: var(--space-medium); overflow: auto; color: var(--faded); font-size: var(--text-small); overflow-wrap: anywhere; }
</style>
