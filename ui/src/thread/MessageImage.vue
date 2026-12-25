<script setup lang="ts">
import { useApi, type Image } from '../api'
import { AppPicture } from '../design'

const props = defineProps<{ roomId: string; messageId: string; author: string; image: Image }>()

const api = useApi()
const load = (signal: AbortSignal) => api.image(props.roomId, props.messageId, props.image.id, signal)
</script>

<template>
  <AppPicture :text="image.description || `Image by ${author}, without a description`" :description="image.description" :load="load" />
</template>
