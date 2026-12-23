<script setup lang="ts">
import type { Agent, Message } from '../api'
import EventItem from './EventItem.vue'
import MessageItem from './MessageItem.vue'

defineProps<{ lines: Message[]; approvalsByQuestion: Map<string, Message[]>; me: string; agents: Agent[] }>()
</script>

<template>
  <div>
    <template v-for="message in lines" :key="message.id">
      <EventItem v-if="message.event" :message="message" :me="me" />
      <MessageItem v-else :message="message" :approvals="approvalsByQuestion.get(message.id)" :me="me" :agents="agents" />
    </template>
  </div>
</template>
