<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
import AppButton from './AppButton.vue'

defineProps<{ label: string; side: 'left' | 'right' }>()
const emit = defineEmits<{ close: [] }>()
const drawer = useTemplateRef('drawer')

// What opens last is on top, so a dialog inside has to wait for the drawer.
const opened = ref(false)
// showModal keeps the focus inside and closes on Escape.
onMounted(() => {
  drawer.value?.showModal()
  opened.value = true
})
// Only close gives the focus back to what had it before. Removing an open dialog drops it.
onBeforeUnmount(() => drawer.value?.close())
</script>

<template>
  <!-- What it holds covers the whole dialog, so a click on the dialog itself is one beside it.
       A dialog that opens inside also tells when it closes, which isn't meant for this one.
       On Escape the browser would hide it before the address says that it is closed, and
       opening it again in between would do nothing. -->
  <dialog ref="drawer" :class="side" :aria-label="label" @cancel.self.prevent="emit('close')" @close.self="emit('close')" @click.self="emit('close')">
    <div class="content">
      <div class="close"><AppButton look="link" @click="emit('close')">Close</AppButton></div>
      <slot v-if="opened" />
    </div>
  </dialog>
</template>

<style scoped>
dialog { margin: 0; border: 0; padding: 0; width: min(320px, 86vw); height: 100dvh; max-height: none; background: var(--paper); color: var(--ink); transition: translate .18s ease-out; }
dialog.right { margin-left: auto; }
dialog::backdrop { background: rgba(10, 12, 18, .45); }
.content { display: flex; flex-direction: column; height: 100%; overflow: auto; }
.close { display: flex; justify-content: flex-end; padding: var(--space-tight) var(--space-medium) 0; }
.close button { min-width: 44px; min-height: 44px; }
@starting-style {
  dialog.left { translate: -100%; }
  dialog.right { translate: 100%; }
}
@media (prefers-reduced-motion: reduce) { dialog { transition: none; } }
</style>
