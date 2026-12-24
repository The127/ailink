<script setup lang="ts">
import { AppButton } from '../design'
import type { DraftImage } from './drafts'
import DraftPicture from './DraftPicture.vue'
import { longestDescription } from './images'

defineProps<{ images: DraftImage[] }>()
const emit = defineEmits<{ describe: [key: number, description: string]; remove: [key: number] }>()
</script>

<template>
  <ul aria-label="Images of your message">
    <li v-for="(image, index) in images" :key="image.key">
      <DraftPicture :file="image.file" />
      <label>
        Describe image {{ index + 1 }} (optional)
        <input
          type="text"
          :maxlength="longestDescription"
          :value="image.description"
          @input="emit('describe', image.key, ($event.target as HTMLInputElement).value)"
          @keydown.enter.prevent
        >
      </label>
      <AppButton look="link" :aria-label="`Remove image ${index + 1}`" @click="emit('remove', image.key)">Remove</AppButton>
    </li>
  </ul>
</template>

<style scoped>
ul { display: grid; gap: var(--space-small); max-height: calc(var(--visible-height) * .3); margin: 0; padding: var(--space-small) var(--space-medium) 0; overflow: auto; list-style: none; }
li { display: flex; align-items: center; gap: var(--space-medium); }
label { flex: 1; min-width: 0; color: var(--faded); font-size: var(--text-small); }
input { display: block; width: 100%; margin-top: var(--space-hair); padding: var(--space-tight) var(--space-small); border: 1px solid var(--rule); border-radius: var(--radius); background: var(--sheet); color: var(--ink); }
button { flex: none; }
</style>
