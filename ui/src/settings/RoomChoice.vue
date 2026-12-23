<script setup lang="ts">
import { computed, useId } from 'vue'
import { choiceNames, useRoomSettings, useSaveRoomSettings, useSettings, type OtherPeople } from './useSettings'

const props = defineProps<{ roomId: string }>()

const id = useId()
const { data: general } = useSettings()
const { data: settings, error: loadError } = useRoomSettings(props.roomId)
const { mutate: save, isPending: saving, variables: saved, error } = useSaveRoomSettings(props.roomId)
// Empty while the room follows the settings for all rooms.
const chosen = computed(() => (saving.value ? saved.value : settings.value?.otherPeople) ?? '')
const problem = computed(() => {
  if (error.value) return `Your choice wasn't saved: ${error.value.message}`
  return loadError.value && !settings.value ? `Your choice can't be loaded: ${loadError.value.message}` : ''
})

function choose(event: Event) {
  save(((event.target as HTMLSelectElement).value || undefined) as OtherPeople | undefined)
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
    </template>
    <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
  </div>
</template>

<style scoped>
.choice { padding: 8px 18px 16px; overflow-wrap: anywhere; }
label { display: block; margin-bottom: 4px; color: var(--faded); font-size: 13px; }
select { width: 100%; min-height: 32px; border: 1px solid var(--rule); border-radius: var(--radius); padding: 2px 4px; background: var(--sheet); color: var(--ink); font: inherit; font-size: 13px; }
</style>
