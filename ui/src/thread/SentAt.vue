<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ time: string }>()

const clock = computed(() => new Date(props.time).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }))
</script>

<template>
  <time :datetime="time">{{ clock }}</time>
</template>

<style scoped>
time { font: var(--text-small) var(--mono); color: var(--faded); }
</style>
