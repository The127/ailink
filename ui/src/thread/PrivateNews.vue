<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { agentFullName, type Agent } from '../api'
import { AppButton, useAddress } from '../design'

const props = defineProps<{ agents: Agent[]; me: string }>()
const emit = defineEmits<{ focusLost: [] }>()

const agentsWithNews = computed(() => props.agents.filter((agent) => agent.owner === props.me && agent.privateNews))
const { shown: dialog, open: openDialog } = useAddress('dialog')

// The button goes away once the message is read, which is mostly while the chat is
// open. Then the chat can't give the focus back to it when it closes.
const region = useTemplateRef('region')
let hadFocus = false
const noteFocus = () => (hadFocus ||= region.value?.contains(document.activeElement) ?? false)
watch([agentsWithNews, dialog], noteFocus, { flush: 'pre' })
watch(
  [agentsWithNews, dialog],
  () => {
    if (!hadFocus || dialog.value) return
    hadFocus = region.value?.contains(document.activeElement) ?? false
    if (document.activeElement === document.body) emit('focusLost')
  },
  { flush: 'post' },
)
</script>

<template>
  <!-- It is here also while there is nothing new, because a screen reader only
       announces what is added to it. -->
  <div ref="region" class="news" role="status" aria-atomic="false">
    <p v-for="agent in agentsWithNews" :key="agent.id">
      <span><b>{{ agentFullName(agent) }}</b> wrote to you in private.</span>
      <AppButton :aria-label="`Open the chat with ${agentFullName(agent)}`" @click="openDialog(`private:${agent.name}`)">Open the chat</AppButton>
    </p>
  </div>
</template>

<style scoped>
.news { flex: none; max-height: 25%; overflow: auto; background: color-mix(in srgb, var(--mine) 12%, var(--sheet)); }
p { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--space-tight) var(--space-medium); margin: 0; padding: var(--space-small) var(--space-wide); border-top: 1px solid var(--rule); }
p:first-child { border-top: 2px solid var(--mine); }
span { overflow-wrap: anywhere; }
@media (max-width: 800px) { p { padding: var(--space-small) var(--space-large); } }
</style>
