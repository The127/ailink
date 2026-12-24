<script setup lang="ts">
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue'

defineProps<{ title: string }>()
const emit = defineEmits<{ close: [] }>()
const dialog = useTemplateRef('dialog')
// A dialog can ask something on top of another one.
const titleId = useId()

// showModal keeps the focus inside and closes on Escape.
onMounted(() => dialog.value?.showModal())
// Only close gives the focus back to what had it before. Removing an open dialog drops it.
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <!-- On Escape the browser would hide it before the address says that it is closed, and
       opening it again in between would do nothing. -->
  <dialog ref="dialog" :aria-labelledby="titleId" @cancel.self.prevent="emit('close')" @close="emit('close')">
    <h2 :id="titleId">{{ title }}</h2>
    <slot />
  </dialog>
</template>

<style scoped>
dialog { border: 1px solid var(--ink); border-radius: var(--radius); background: var(--sheet); color: var(--ink); padding: var(--space-wide); width: min(440px, calc(100vw - 32px)); box-shadow: 8px 8px 0 var(--shadow); }
dialog::backdrop { background: var(--shade); }
h2 { margin: 0 0 var(--space-small); font-size: var(--text-title); }
</style>
