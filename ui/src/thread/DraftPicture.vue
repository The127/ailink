<!-- The field next to it says what it is, so screen readers skip it. -->
<script setup lang="ts">
import { toRef } from 'vue'
import { useObjectUrl } from './useObjectUrl'

const props = defineProps<{ file: Blob }>()
const url = useObjectUrl(toRef(props, 'file'))
</script>

<template>
  <img :src="url" alt="">
</template>

<style scoped>
img { flex: none; width: 64px; height: 64px; object-fit: contain; border-radius: var(--radius); background: var(--well); }
</style>
