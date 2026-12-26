<script setup lang="ts">
import { ReplyIcon, Trash2Icon } from '@lucide/vue'
import { computed, inject, useId } from 'vue'
import { agentFullName, isAgentName, ownerOf, type Agent, type Message } from '../api'
import { AppAgentIcon, AppButton, AppIcon } from '../design'
import AnsweredMessage from './AnsweredMessage.vue'
import ApprovalNote from './ApprovalNote.vue'
import { authorColour } from './authorColour'
import GotNote from './GotNote.vue'
import LetThroughNote from './LetThroughNote.vue'
import MessageChoices from './MessageChoices.vue'
import MessageImages from './MessageImages.vue'
import MessageText from './MessageText.vue'
import OverLimitNote from './OverLimitNote.vue'
import SentAt from './SentAt.vue'
import WaitingNote from './WaitingNote.vue'
import { roomIdKey } from './writeToThread'

const props = defineProps<{ message: Message; approvals?: Message[]; answer?: Message; me: string; agents: Agent[]; isPrivate?: boolean }>()
defineEmits<{ reply: []; showMessage: [messageId: string]; delete: [] }>()

const textId = useId()
const roomId = inject(roomIdKey, undefined)

// The server decides it again. A choice goes away with its question.
const deletable = computed(() => !props.message.deleted && !props.message.answer && ownerOf(props.message.author) === props.me)

// The server names every AI that the message waits for, also after the approval
// and also one that isn't in the room, like a mistyped name.
const waitsFor = computed(() => {
  const approved = new Set(props.approvals?.map((message) => message.approval?.agent))
  const names = new Set(props.message.waitsFor?.filter((name) => !approved.has(name)))
  return props.agents.filter((agent) => names.has(agentFullName(agent)))
})
// Like above, it can name an AI that isn't in the room.
const letThroughTo = computed(() => props.agents.filter((agent) => props.message.letThroughTo?.includes(agentFullName(agent))))
const overLimitFor = computed(() => props.agents.filter((agent) => props.message.overLimitFor?.includes(agentFullName(agent))))

const gotBy = computed(() => props.agents.filter((agent) => agent.gotMessageIds?.includes(props.message.id)))
</script>

<template>
  <article :class="{ private: isPrivate }" :style="{ '--who': authorColour(message.author, me) }">
    <div class="who">
      <b>{{ message.author }}<AppAgentIcon v-if="isAgentName(message.author)" class="mark" /><i v-else class="mark" /></b>
      <AppButton v-if="!message.deleted && !isPrivate" look="link" class="action" :aria-label="`Reply to this message by ${message.author}`" @click="$emit('reply')"><AppIcon :icon="ReplyIcon" />Reply</AppButton>
      <AppButton v-if="deletable" look="link" class="action" :aria-label="`Delete this message by ${message.author}`" @click="$emit('delete')"><AppIcon :icon="Trash2Icon" />Delete</AppButton>
      <SentAt :time="message.sentAt" />
    </div>
    <p v-if="message.deleted" class="deleted">This message was deleted.</p>
    <div v-else>
      <AnsweredMessage v-if="message.replyTo" :reply="message.replyTo" :me="me" @show="$emit('showMessage', message.replyTo.messageId)" />
      <!-- A choice is what an AI wrote, so it shows as it is. -->
      <MessageText :id="textId" :text="message.text" :mentions="message.mentions ?? []" :me="me" :as-written="Boolean(message.answer)" />
      <MessageImages v-if="message.images && roomId" :room-id="roomId" :message-id="message.id" :author="message.author" :images="message.images" />
      <MessageChoices v-if="message.choices" :question="message" :text-id="textId" :answer="answer" :me="me" :agents="agents" />
      <ApprovalNote v-for="approval in approvals" :key="approval.id" :approval="approval" :me="me" />
      <LetThroughNote v-for="agent in letThroughTo" :key="agent.id" :agent="agent" />
      <OverLimitNote v-for="agent in overLimitFor" :key="agent.id" :agent="agent" />
      <WaitingNote v-for="agent in waitsFor" :key="agent.id" :agent="agent" />
      <GotNote v-for="agent in gotBy" :key="agent.id" :agent="agent" />
    </div>
  </article>
</template>

<style scoped>
article { display: grid; grid-template-columns: 164px minmax(0, 68ch); gap: var(--space-large); padding: var(--space-small) var(--space-wide); }
.who { text-align: right; color: var(--who); overflow-wrap: anywhere; }
.mark { margin-left: var(--space-small); }
i { display: inline-block; width: 8px; height: 8px; background: var(--who); border-radius: 50%; }
.who b { display: block; }
.action { margin-right: var(--space-small); }
.deleted { margin: 0; color: var(--faded); font-style: italic; }
@media (hover: none) {
  .action { min-height: 24px; }
}
/* With a mouse it shows on the message under it. A keyboard finds it too. */
@media (hover: hover) {
  .action:not(:focus-visible) { opacity: 0; }
  article:hover .action { opacity: 1; }
}
/* The dialog of a private chat is as narrow as a phone. */
.private { grid-template-columns: minmax(0, 1fr); gap: 0; }
.private .who { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--space-small); }
.private .action { order: 1; }
@media (max-width: 800px) {
  article { grid-template-columns: minmax(0, 1fr); gap: 0; padding: var(--space-small) var(--space-large); }
  .who { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--space-small); }
  .action { order: 1; margin: 0; padding: 0 var(--space-small); }
}
</style>
