<script setup lang="ts">
import type { Image } from '../api'
import MessageImage from './MessageImage.vue'

defineProps<{ roomId: string; messageId: string; author: string; images: Image[] }>()
</script>

<template>
  <div class="images">
    <MessageImage v-for="image in images" :key="image.id" :room-id="roomId" :message-id="messageId" :author="author" :image="image" />
  </div>
</template>

<style scoped>
.images { display: flex; flex-wrap: wrap; gap: var(--space-small); margin-top: var(--space-small); }
</style>
