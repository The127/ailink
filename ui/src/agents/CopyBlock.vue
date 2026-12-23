<script setup lang="ts">
import { CopyIcon } from '@lucide/vue'
import { onUnmounted, ref } from 'vue'
import { AppButton, AppIcon } from '../design'

const props = defineProps<{ text: string; label: string }>()

const status = ref('')
const failed = ref(false)
let forget: ReturnType<typeof setTimeout> | undefined

async function copy() {
  clearTimeout(forget)
  // A screen reader only announces a change, so a second copy starts empty.
  status.value = ''
  failed.value = false
  try {
    // navigator.clipboard is missing outside a secure context, which throws here too.
    await navigator.clipboard.writeText(props.text)
    status.value = 'Copied'
    // The next copy replaces the clipboard, so "Copied" must not stay.
    forget = setTimeout(() => (status.value = ''), 4000)
  } catch {
    failed.value = true
    status.value = "Couldn't copy. Select the text and copy it yourself."
  }
}

onUnmounted(() => clearTimeout(forget))
</script>

<template>
  <pre>{{ text }}</pre>
  <div class="copy">
    <span role="status" :class="{ problem: failed }">{{ status }}</span>
    <AppButton :aria-label="label" @click="copy"><AppIcon :icon="CopyIcon" />Copy</AppButton>
  </div>
</template>

<style scoped>
pre { margin: var(--space-small) 0; padding: var(--space-small) var(--space-medium); background: var(--well); border-radius: var(--radius); font: var(--text-small)/1.5 var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
.copy { display: flex; align-items: center; justify-content: flex-end; gap: var(--space-medium); margin-bottom: var(--space-medium); }
.problem { margin: 0; }
</style>
