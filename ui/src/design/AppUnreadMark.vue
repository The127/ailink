<script setup lang="ts">
defineProps<{ label: string }>()
</script>

<template>
  <span class="unread" role="img" :aria-label="label" :title="label" />
</template>

<style scoped>
/* A border, because forced colors take a background away. */
.unread { display: inline-block; flex: none; width: 10px; height: 10px; border: 5px solid var(--mine); border-radius: 50%; }
</style>
