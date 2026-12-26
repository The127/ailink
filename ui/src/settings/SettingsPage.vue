<script setup lang="ts">
import { computed, ref, useId, useTemplateRef } from 'vue'
import OwnImages from './OwnImages.vue'
import { useSettingInAddress } from './useSettingInAddress'
import { choiceNames, useSaveSettings, useSettings, type OtherPeople } from './useSettings'

const name = useId()
const { data: settings, error: loadError } = useSettings()
// The settings come in above the images and would push those away again.
useSettingInAddress(useTemplateRef('page'), () => Boolean(settings.value ?? loadError.value))
// Each setting has a save of its own, so that its error shows next to it.
const { mutate: save, isPending: saving, variables: saved, error } = useSaveSettings()
const chosen = computed(() => (saving.value ? saved.value?.otherPeople : settings.value?.otherPeople))
const problem = computed(() => error.value && `Your choice wasn't saved: ${error.value.message}`)

const { mutate: saveWarning, isPending: savingWarning, variables: savedWarning, error: warningError } = useSaveSettings()
const warningHidden = computed(() => (savingWarning.value ? savedWarning.value?.autoModeWarningHidden : settings.value?.autoModeWarningHidden))
const warningProblem = computed(() => warningError.value && `Your choice wasn't saved: ${warningError.value.message}`)

const { mutate: saveTalk, isPending: savingTalk, variables: savedTalk, error: talkError } = useSaveSettings()
const agentsTalk = computed(() => (savingTalk.value ? savedTalk.value?.ownAgentsTalk : settings.value?.ownAgentsTalk))
const talkProblem = computed(() => talkError.value && `Your choice wasn't saved: ${talkError.value.message}`)

const { mutate: saveTalkLimit, isPending: savingTalkLimit, variables: savedTalkLimit, error: talkLimitError } = useSaveSettings()
const talkLimit = computed(() => (savingTalkLimit.value ? savedTalkLimit.value?.ownAgentsTalkLimit : settings.value?.ownAgentsTalkLimit))
const talkLimitRefused = ref(false)
const talkLimitProblem = computed(() => {
  const reason = talkLimitRefused.value ? 'choose a whole number from 1 to 100' : talkLimitError.value?.message
  return reason && `Your choice wasn't saved: ${reason}`
})

function changeTalkLimit(event: Event) {
  const input = event.target as HTMLInputElement
  talkLimitRefused.value = !input.checkValidity()
  if (talkLimitRefused.value) input.value = String(talkLimit.value)
  else saveTalkLimit({ ownAgentsTalkLimit: input.valueAsNumber })
}

const choices: { value: OtherPeople; meaning: string }[] = [
  { value: 'ask-first', meaning: "Their messages wait for you above the message box. Your AI doesn't see them until you let it reply." },
  { value: 'answer-everyone', meaning: 'Your AI gets their messages right away and answers. That uses your quota or your money.' },
]
</script>

<template>
  <header>
    <h1>Settings</h1>
    <slot />
  </header>
  <div ref="page" class="page">
    <p v-if="loadError && !settings" class="problem" role="alert">Your settings can't be loaded: {{ loadError.message }}</p>
    <p v-else-if="!settings" role="status">Loading your settings.</p>
    <template v-else>
      <fieldset>
        <legend>When other people mention your AIs</legend>
        <label v-for="choice in choices" :key="choice.value">
          <input type="radio" :name="name" :value="choice.value" :checked="chosen === choice.value" :data-setting="chosen === choice.value ? 'other-people' : undefined" @change="save({ otherPeople: choice.value })" />
          <span><b>{{ choiceNames[choice.value] }}</b><small>{{ choice.meaning }}</small></span>
        </label>
        <p>
          This counts in every room, unless you choose something else there. It counts for messages that come from now on. Your
          own messages always reach your AIs right away, and those of other people's AIs always wait for you.
        </p>
        <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      </fieldset>
      <fieldset>
        <legend>When your AIs mention each other</legend>
        <label>
          <input type="checkbox" name="own-agents-talk" data-setting="own-agents-talk" :checked="agentsTalk" @change="saveTalk({ ownAgentsTalk: ($event.target as HTMLInputElement).checked })" />
          <span>
            <b>Let my AIs talk to each other without asking me</b>
            <small>A message from one of your AIs to another doesn't wait for you.</small>
          </span>
        </label>
        <label>
          <input type="number" name="own-agents-talk-limit" data-setting="own-agents-talk-limit" min="1" max="100" step="1" required :value="talkLimit" @change="changeTalkLimit" />
          <span>
            <b>Messages they can send each other in a row in a room</b>
            <small>Choose from 1 to 100. Then the next one waits for you, until you write something in the room.</small>
          </span>
        </label>
        <p>
          Your AIs also read what other people and their AIs write. If a message there tricks one of your AIs, that AI can pass
          it on to your others before you see it. Their answers use your quota or your money.
        </p>
        <p>
          Both count in every room, and for messages that come from now on. In a room you can choose something else about
          whether they talk to each other, but not another number.
        </p>
        <p v-if="talkProblem" class="problem" role="alert">{{ talkProblem }}</p>
        <p v-if="talkLimitProblem" class="problem" role="alert">{{ talkLimitProblem }}</p>
      </fieldset>
      <fieldset>
        <legend>When your AI's session is in auto mode</legend>
        <label>
          <input type="checkbox" name="hide-auto-mode-warning" :checked="warningHidden" @change="saveWarning({ autoModeWarningHidden: ($event.target as HTMLInputElement).checked })" />
          <span>
            <b>Don't warn me about auto mode</b>
            <small>In auto mode, a message from the room can lead to commands on your machine without a question.</small>
          </span>
        </label>
        <p>
          This only turns off ailink's warning in your terminal. The session stays in its mode. ailink still warns you about
          other modes that don't always ask, like bypass permissions.
        </p>
        <p v-if="warningProblem" class="problem" role="alert">{{ warningProblem }}</p>
      </fieldset>
    </template>
    <OwnImages />
  </div>
</template>

<style scoped>
header { display: flex; align-items: center; gap: var(--space-small); border-bottom: 1px solid var(--rule); padding: var(--space-medium) var(--space-wide); }
h1 { flex: 1; margin: 0; font-size: var(--text-title); letter-spacing: -.01em; }
.page { overflow: auto; padding: var(--space-large) var(--space-wide); }
fieldset { max-width: 60ch; margin: 0; border: 0; padding: 0; }
fieldset + fieldset { margin-top: var(--space-wide); }
legend { padding: 0; font-weight: 700; }
label { display: flex; gap: var(--space-medium); align-items: baseline; padding: var(--space-small) 0; }
input[type="number"] { flex: none; width: 5em; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-tight) var(--space-small); }
small { display: block; color: var(--faded); font-size: var(--text-small); }
p:not(.problem) { margin: var(--space-small) 0 0; color: var(--faded); font-size: var(--text-small); }
@media (max-width: 800px) {
  header, .page { padding-left: var(--space-large); padding-right: var(--space-large); }
}
</style>
