<script setup lang="ts" generic="Option extends { id: string; name: string }">
import { ListboxContent, ListboxFilter, ListboxItem, ListboxRoot } from 'reka-ui'
import { computed, ref } from 'vue'

const props = defineProps<{ label: string; options: Option[]; nothing: string }>()
const emit = defineEmits<{ pick: [id: string] }>()

const typed = ref('')
const found = computed(() => {
  const part = typed.value.trim().toLowerCase()
  return props.options.filter((option) => option.name.toLowerCase().includes(part))
})
</script>

<template>
  <ListboxRoot highlight-on-hover>
    <ListboxFilter v-model="typed" class="filter" auto-focus :aria-label="label" autocomplete="off" />
    <ListboxContent class="found" :aria-label="label">
      <ListboxItem v-for="option in found" :key="option.id" :value="option.id" class="option" @select="emit('pick', option.id)">
        {{ option.name }}
      </ListboxItem>
    </ListboxContent>
    <p v-if="found.length === 0" role="status">{{ nothing }}</p>
  </ListboxRoot>
</template>

<style scoped>
.filter { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: 8px 10px; }
.found { max-height: min(50vh, 360px); overflow: auto; margin-top: 8px; outline: none; }
.option { padding: 8px 10px; cursor: pointer; overflow-wrap: anywhere; }
.option[data-highlighted] { background: var(--well); box-shadow: inset 3px 0 var(--mine); outline: none; }
p { margin: 8px 0 0; color: var(--faded); }
</style>
