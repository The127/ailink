<script setup lang="ts" generic="Option extends { id: string; name: string; note?: string }">
import { ListboxContent, ListboxFilter, ListboxItem, ListboxRoot } from 'reka-ui'
import { computed, ref } from 'vue'

// The note shows after the name, and the search leaves it out.
const props = defineProps<{ label: string; options: Option[]; nothing: string }>()
const emit = defineEmits<{ pick: [id: string] }>()

const typed = ref('')
const found = computed(() => {
  const part = typed.value.trim().toLowerCase()
  return props.options.filter((option) => option.name.toLowerCase().includes(part))
})
</script>

<template>
  <!-- The list gets shorter while you type and moves away from a resting pointer.
       Reka UI would then drop the highlight, and Enter would do nothing. -->
  <div @pointerleave.capture.stop>
    <ListboxRoot highlight-on-hover>
      <ListboxFilter v-model="typed" class="filter" auto-focus :aria-label="label" autocomplete="off" />
      <ListboxContent class="found" :aria-label="label">
        <ListboxItem v-for="option in found" :key="option.id" :value="option.id" class="option" @select="emit('pick', option.id)">
          {{ option.name }} <small v-if="option.note">{{ option.note }}</small>
        </ListboxItem>
      </ListboxContent>
      <p v-if="found.length === 0" role="status">{{ nothing }}</p>
    </ListboxRoot>
  </div>
</template>

<style scoped>
.filter { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
.found { max-height: min(50vh, 360px); overflow: auto; margin-top: var(--space-small); outline: none; }
.option { padding: var(--space-small) var(--space-medium); cursor: pointer; overflow-wrap: anywhere; }
.option[data-highlighted] { background: var(--well); box-shadow: inset 3px 0 var(--mine); outline: none; }
small { margin-left: var(--space-small); color: var(--faded); }
p { margin: var(--space-small) 0 0; color: var(--faded); }
</style>
