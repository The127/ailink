<script setup lang="ts">
import { computed, useId, useTemplateRef } from 'vue'
import { AppSelect, settingsAddress } from '../design'
import { useSettingInAddress } from './useSettingInAddress'
import { choiceNames, useRoomSettings, useSaveRoomSettings, useSettings, type OtherPeople } from './useSettings'

const props = defineProps<{ roomId: string }>()

const id = useId()
const talkId = useId()
const { data: general } = useSettings()
const { data: settings, error: loadError } = useRoomSettings(props.roomId)
useSettingInAddress(useTemplateRef('choice'), () => settings.value !== undefined)
const { mutate: save, isPending: saving, variables: saved, error } = useSaveRoomSettings(props.roomId)
// Empty while the room follows the settings for all rooms.
const chosen = computed(() => (saving.value ? saved.value?.otherPeople : settings.value?.otherPeople) ?? '')
const { mutate: saveTalk, isPending: savingTalk, variables: savedTalk, error: talkError } = useSaveRoomSettings(props.roomId)
const talkChosen = computed(() => {
  const allowed = savingTalk.value ? savedTalk.value?.ownAgentsTalk : settings.value?.ownAgentsTalk
  return allowed === undefined || allowed === null ? '' : talkValue(allowed)
})
const problem = computed(() => {
  const saveError = error.value ?? talkError.value
  if (saveError) return `Your choice wasn't saved: ${saveError.message}`
  return loadError.value && !settings.value ? `Your choice can't be loaded: ${loadError.value.message}` : ''
})

function choose(event: Event) {
  save({ otherPeople: ((event.target as HTMLSelectElement).value || null) as OtherPeople | null })
}

const talkNames = { ask: 'Ask me first', talk: 'Let them talk' }

function talkValue(allowed: boolean): keyof typeof talkNames {
  return allowed ? 'talk' : 'ask'
}

function chooseTalk(event: Event) {
  const value = (event.target as HTMLSelectElement).value
  saveTalk({ ownAgentsTalk: value ? value === talkValue(true) : null })
}
</script>

<template>
  <div ref="choice" class="choice">
    <template v-if="settings">
      <label :for="id">When other people mention your AIs here</label>
      <AppSelect :id="id" :value="chosen" @change="choose" small>
        <option value="">My settings{{ general ? ` (${choiceNames[general.otherPeople].toLowerCase()})` : '' }}</option>
        <option v-for="(name, value) in choiceNames" :key="value" :value="value">{{ name }}</option>
      </AppSelect>
      <label :for="talkId">When your AIs mention each other here</label>
      <AppSelect :id="talkId" :value="talkChosen" :aria-describedby="`${talkId}-risk`" data-setting="own-agents-talk" @change="chooseTalk" small>
        <option value="">My settings{{ general ? ` (${talkNames[talkValue(general.ownAgentsTalk)].toLowerCase()})` : '' }}</option>
        <option v-for="(name, value) in talkNames" :key="value" :value="value">{{ name }}</option>
      </AppSelect>
      <small :id="`${talkId}-risk`">If you let them talk, a message that tricks one of them can reach the next before you see it.</small>
      <small><RouterLink :to="settingsAddress('other-people')">Choose for every room</RouterLink></small>
    </template>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
  </div>
</template>

<style scoped>
.choice { padding: var(--space-small) var(--space-large) var(--space-large); overflow-wrap: anywhere; }
.select + label { margin-top: var(--space-medium); }
a { color: inherit; }
small { display: block; margin-top: var(--space-tight); color: var(--faded); font-size: var(--text-small); }
label { display: block; margin-bottom: var(--space-tight); color: var(--faded); font-size: var(--text-small); }
</style>
