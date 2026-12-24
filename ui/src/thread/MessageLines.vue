<script setup lang="ts">
import type { Agent, Message } from '../api'
import EventItem from './EventItem.vue'
import MessageItem from './MessageItem.vue'
import NewMessagesLine from './NewMessagesLine.vue'

defineProps<{ lines: Message[]; approvalsByQuestion: Map<string, Message[]>; answersByQuestion: Map<string, Message>; me: string; agents: Agent[]; firstUnreadId?: string; isPrivate?: boolean }>()
defineEmits<{ reply: [message: Message]; showMessage: [messageId: string]; delete: [messageId: string] }>()
</script>

<template>
  <div>
    <template v-for="message in lines" :key="message.id">
      <NewMessagesLine v-if="message.id === firstUnreadId" />
      <EventItem v-if="message.event" :message="message" :me="me" />
      <MessageItem
        v-else
        :data-message="message.id"
        :message="message"
        :approvals="approvalsByQuestion.get(message.id)"
        :answer="answersByQuestion.get(message.id)"
        :me="me"
        :agents="agents"
        :is-private="isPrivate"
        @reply="$emit('reply', message)"
        @show-message="$emit('showMessage', $event)"
        @delete="$emit('delete', message.id)"
      />
    </template>
  </div>
</template>
