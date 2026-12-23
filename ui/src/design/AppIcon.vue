<!-- A Lucide icon in front of a button's text. Lucide hides it from screen readers, so the text alone names the button. -->
<script setup lang="ts">
import type { LucideIcon } from '@lucide/vue'

defineProps<{ icon: LucideIcon }>()
</script>

<template>
  <component :is="icon" class="icon" />
</template>

<style scoped>
.icon { flex: none; width: 1.15em; height: 1.15em; margin-right: .45em; vertical-align: -.2em; }
</style>
