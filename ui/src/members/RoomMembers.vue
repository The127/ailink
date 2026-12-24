<script setup lang="ts">
import { UserPlusIcon } from '@lucide/vue'
import { computed, toRef, watch } from 'vue'
import { useLoadProblem, type Member } from '../api'
import { AppButton, AppIcon, AppPanelHeading, personColour, useAddress } from '../design'
import HandOverDialog from './HandOverDialog.vue'
import InvitePersonDialog from './InvitePersonDialog.vue'
import RemoveMemberDialog from './RemoveMemberDialog.vue'
import TakeOverDialog from './TakeOverDialog.vue'
import { useMembers, useRemoveMember } from './useMembers'

const props = defineProps<{ roomId: string; me: string }>()
const emit = defineEmits<{ left: [] }>()

const membersQuery = useMembers(props.roomId)
const members = membersQuery.data
const loadProblem = useLoadProblem(membersQuery)

const { shown: dialog, open, close } = useAddress('dialog')

// The member who manages the room can remove the others, and stays.
const manager = computed(() => members.value?.find((member) => member.manages))
const iManage = computed(() => manager.value?.username === props.me)
const others = computed(() => members.value?.filter(({ username }) => username !== props.me) ?? [])
const canRemove = ({ username, manages }: Member) => !manages && (username === props.me || iManage.value)
// The address could name anyone, so only someone I may remove counts.
const removed = computed(() => members.value?.find((member) => dialog.value === `remove-person:${member.id}` && canRemove(member)))

const { mutate: remove, isPending: removing, error, variables, reset } = useRemoveMember(toRef(props, 'roomId'), (memberId) => {
  if (members.value?.find(({ id }) => id === memberId)?.username === props.me) emit('left')
  else close()
})
const problem = computed(() => {
  if (!error.value) return undefined
  const failed = members.value?.find(({ id }) => id === variables.value)
  return `${failed?.username === props.me ? 'Leaving failed' : 'Removing the person failed'}: ${error.value.message}`
})
// What went wrong with one person says nothing about the next.
watch(removed, (next, before) => next && next.id !== before?.id && !removing.value && reset())

function removeOnce() {
  if (!removing.value && removed.value) remove(removed.value.id)
}
</script>

<template>
  <AppPanelHeading>People</AppPanelHeading>
  <p v-if="loadProblem" class="problem pad" role="status">The people can't be loaded: {{ loadProblem }}. Trying again.</p>
  <ul v-if="members" aria-label="People in this room">
    <li v-for="member in members" :key="member.id" :style="{ '--who': personColour(member.username, me) }">
      <b>{{ member.username }}</b>
      <AppButton
        v-if="canRemove(member)"
        look="link"
        :aria-label="member.username === me ? 'Leave this room' : `Remove ${member.username}`"
        @click="open(`remove-person:${member.id}`)"
      >
        {{ member.username === me ? 'Leave' : 'Remove' }}
      </AppButton>
      <template v-if="member.manages">
        <AppButton v-if="iManage && others.length" look="link" aria-label="Hand over this room" @click="open('hand-over')">Hand over</AppButton>
        <AppButton v-if="!iManage && member.away" look="link" aria-label="Take over this room" @click="open('take-over')">Take over</AppButton>
        <small>Manages the room{{ member.away ? ', away for long' : '' }}</small>
      </template>
    </li>
  </ul>
  <!-- Someone can close the dialog before the answer comes. -->
  <p v-if="problem && !removed" class="problem pad" role="alert">{{ problem }}</p>
  <div class="pad"><AppButton @click="open('invite-person')"><AppIcon :icon="UserPlusIcon" />Invite someone</AppButton></div>
  <InvitePersonDialog v-if="dialog === 'invite-person'" :room-id="roomId" @close="close" />
  <HandOverDialog v-if="dialog === 'hand-over' && iManage && others.length" :room-id="roomId" :others="others" @close="close" />
  <TakeOverDialog v-if="dialog === 'take-over' && manager && !iManage" :room-id="roomId" :manager="manager" @close="close" />
  <RemoveMemberDialog
    v-if="removed"
    :member="removed"
    :me="me"
    :busy="removing"
    :problem="problem"
    @close="close"
    @remove="removeOnce"
  />
</template>

<style scoped>
ul { list-style: none; margin: 0; padding: 0 var(--space-large); }
li { display: grid; grid-template-columns: 1fr auto; gap: 0 var(--space-small); align-items: baseline; padding-top: var(--space-tight); }
small { grid-column: 1 / -1; color: var(--faded); }
b { color: var(--who); overflow-wrap: anywhere; }
.pad { display: grid; margin: 0; padding: var(--space-small) var(--space-large); overflow-wrap: anywhere; }
</style>
