<script setup lang="ts">
import type { Reply } from '../api'
import { authorColour } from './authorColour'

defineProps<{ reply: Reply; me: string }>()
defineEmits<{ show: [] }>()
</script>

<template>
  <button type="button" data-answered :style="{ '--who': authorColour(reply.author ?? '', me) }" @click="$emit('show')">
    Replies to <b>{{ reply.author }}</b> <i v-if="reply.deleted">This message was deleted.</i><template v-else>{{ reply.text }}</template>
  </button>
</template>

<style scoped>
button { display: block; max-width: 100%; min-height: 24px; margin: 0 0 var(--space-tight); padding: 0 0 0 var(--space-medium); overflow: hidden; border: 0; border-left: 3px solid var(--who); background: none; color: var(--faded); font-size: var(--text-small); text-align: left; text-overflow: ellipsis; white-space: nowrap; }
button:hover { text-decoration: underline; }
b { color: var(--who); }
</style>
