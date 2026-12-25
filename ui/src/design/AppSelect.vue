<!-- A browser select with ailink's own arrow, because the browser's arrow looks different in every browser and sits against the border. The select stays the browser's, so the keyboard, screen readers and the picker on phones go on working. -->
<script setup lang="ts" generic="T extends string | number">
import { ChevronDownIcon } from '@lucide/vue'

defineOptions({ inheritAttrs: false })

defineProps<{ modelValue?: T; small?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()

function pick(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  emit('update:modelValue', value as T)
}
</script>

<template>
  <span class="select" :class="{ small }">
    <select :value="modelValue" @change="pick" v-bind="$attrs">
      <slot />
    </select>
    <ChevronDownIcon class="arrow" />
  </span>
</template>

<style scoped>
.select { position: relative; display: block; }
select { appearance: none; width: 100%; min-height: 36px; border: 1px solid var(--ink); border-radius: var(--radius); padding: var(--space-tight) var(--space-medium); padding-right: calc(var(--space-medium) + 1.15em + var(--space-tight)); background: var(--sheet); color: var(--ink); font: inherit; text-overflow: ellipsis; }
/* The drop-down sits in a line of text or in the narrow side column, so it takes less room than a field on its own. */
.small select { font-size: var(--text-small); min-height: 0; padding: var(--space-hair) var(--space-small); padding-right: calc(var(--space-small) + 1.15em + var(--space-tight)); }
/* The arrow has the same space to the border as the text, and the select's padding-right keeps a long entry out of it. */
.arrow { position: absolute; top: 50%; right: var(--space-medium); translate: 0 -50%; width: 1.15em; height: 1.15em; pointer-events: none; }
.small .arrow { right: var(--space-small); }
</style>
