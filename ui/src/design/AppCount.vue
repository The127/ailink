<script setup lang="ts">
defineProps<{ count: number; label: string }>()
</script>

<template>
  <span v-if="count > 0" class="count" role="img" :aria-label="`${count} ${label}`" :title="`${count} ${label}`">{{ count }}</span>
</template>

<style scoped>
.count { flex: none; background: var(--wait); color: var(--wait-ink); border-radius: var(--radius); padding: 0 var(--space-small); font: 700 var(--text-small)/18px var(--mono); }
</style>
