<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'

defineProps<{ title: string }>()
const emit = defineEmits<{ close: [] }>()
const dialog = useTemplateRef('dialog')

// showModal keeps the focus inside and closes on Escape.
onMounted(() => dialog.value?.showModal())
// Only close gives the focus back to what had it before. Removing an open dialog drops it.
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <!-- On Escape the browser would hide it before the address says that it is closed, and
       opening it again in between would do nothing. -->
  <dialog ref="dialog" aria-labelledby="dialog-title" @cancel.self.prevent="emit('close')" @close="emit('close')">
    <h2 id="dialog-title">{{ title }}</h2>
    <slot />
  </dialog>
</template>

<style scoped>
dialog { border: 1px solid var(--ink); border-radius: 4px; background: var(--sheet); color: var(--ink); padding: var(--space-wide); width: min(440px, calc(100vw - 32px)); box-shadow: 8px 8px 0 rgba(0, 0, 0, .18); }
dialog::backdrop { background: rgba(10, 12, 18, .45); }
h2 { margin: 0 0 var(--space-small); font-size: var(--text-title); }
</style>
