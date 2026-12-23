<script setup lang="ts">
import { computed, useId } from 'vue'
import { choiceNames, useRoomSettings, useSaveRoomOwnAgentsTalk, useSaveRoomSettings, useSettings, type OtherPeople } from './useSettings'

const props = defineProps<{ roomId: string }>()

const id = useId()
const talkId = useId()
const { data: general } = useSettings()
const { data: settings, error: loadError } = useRoomSettings(props.roomId)
const { mutate: save, isPending: saving, variables: saved, error } = useSaveRoomSettings(props.roomId)
// Empty while the room follows the settings for all rooms.
const chosen = computed(() => (saving.value ? saved.value : settings.value?.otherPeople) ?? '')
const { mutate: saveTalk, isPending: savingTalk, variables: savedTalk, error: talkError } = useSaveRoomOwnAgentsTalk(props.roomId)
const talkChosen = computed(() => {
  const allowed = savingTalk.value ? savedTalk.value : settings.value?.ownAgentsTalk
  return allowed === undefined ? '' : talkValue(allowed)
})
const problem = computed(() => {
  const saveError = error.value ?? talkError.value
  if (saveError) return `Your choice wasn't saved: ${saveError.message}`
  return loadError.value && !settings.value ? `Your choice can't be loaded: ${loadError.value.message}` : ''
})

function choose(event: Event) {
  save(((event.target as HTMLSelectElement).value || undefined) as OtherPeople | undefined)
}

const talkNames = { ask: 'Ask me first', talk: 'Let them talk' }

function talkValue(allowed: boolean): keyof typeof talkNames {
  return allowed ? 'talk' : 'ask'
}

function chooseTalk(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  saveTalk(value ? value === talkValue(true) : undefined)
}
</script>

<template>
  <div class="choice">
    <template v-if="settings">
      <label :for="id">When other people mention your AIs here</label>
      <select :id="id" :value="chosen" @change="choose">
        <option value="">My settings{{ general ? ` (${choiceNames[general.otherPeople].toLowerCase()})` : '' }}</option>
        <option v-for="(name, value) in choiceNames" :key="value" :value="value">{{ name }}</option>
      </select>
      <label :for="talkId">When your AIs mention each other here</label>
      <select :id="talkId" :value="talkChosen" :aria-describedby="`${talkId}-risk`" @change="chooseTalk">
        <option value="">My settings{{ general ? ` (${talkNames[talkValue(general.ownAgentsTalk)].toLowerCase()})` : '' }}</option>
        <option v-for="(name, value) in talkNames" :key="value" :value="value">{{ name }}</option>
      </select>
      <small :id="`${talkId}-risk`">If you let them talk, a message that tricks one of them can reach the next before you see it.</small>
    </template>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
  </div>
</template>

<style scoped>
.choice { padding: var(--space-small) var(--space-large) var(--space-large); overflow-wrap: anywhere; }
select + label { margin-top: var(--space-medium); }
small { display: block; margin-top: var(--space-tight); color: var(--faded); font-size: var(--text-small); }
label { display: block; margin-bottom: var(--space-tight); color: var(--faded); font-size: var(--text-small); }
select { width: 100%; min-height: 32px; border: 1px solid var(--rule); border-radius: var(--radius); padding: var(--space-hair) var(--space-tight); background: var(--sheet); color: var(--ink); font: inherit; font-size: var(--text-small); }
</style>
