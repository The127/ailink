<script setup lang="ts">
import { computed, ref, useId } from 'vue'
import OwnImages from './OwnImages.vue'
import {
  choiceNames, useSaveAutoModeWarning, useSaveOwnAgentsTalk, useSaveOwnAgentsTalkLimit, useSaveSettings, useSettings, type OtherPeople,
} from './useSettings'

const name = useId()
const { data: settings, error: loadError } = useSettings()
const { mutate: save, isPending: saving, variables: saved, error } = useSaveSettings()
const chosen = computed(() => (saving.value ? saved.value : settings.value?.otherPeople))
const problem = computed(() => error.value && `Your choice wasn't saved: ${error.value.message}`)

const { mutate: saveWarning, isPending: savingWarning, variables: savedWarning, error: warningError } = useSaveAutoModeWarning()
const warningHidden = computed(() => (savingWarning.value ? savedWarning.value : settings.value?.autoModeWarningHidden))
const warningProblem = computed(() => warningError.value && `Your choice wasn't saved: ${warningError.value.message}`)

const { mutate: saveTalk, isPending: savingTalk, variables: savedTalk, error: talkError } = useSaveOwnAgentsTalk()
const agentsTalk = computed(() => (savingTalk.value ? savedTalk.value : settings.value?.ownAgentsTalk))
const talkProblem = computed(() => talkError.value && `Your choice wasn't saved: ${talkError.value.message}`)

const { mutate: saveTalkLimit, isPending: savingTalkLimit, variables: savedTalkLimit, error: talkLimitError } = useSaveOwnAgentsTalkLimit()
const talkLimit = computed(() => (savingTalkLimit.value ? savedTalkLimit.value : settings.value?.ownAgentsTalkLimit))
const talkLimitRefused = ref(false)
const talkLimitProblem = computed(() => {
  const reason = talkLimitRefused.value ? 'choose a whole number from 1 to 100' : talkLimitError.value?.message
  return reason && `Your choice wasn't saved: ${reason}`
})

function changeTalkLimit(event: Event) {
  const input = event.target as HTMLInputElement
  talkLimitRefused.value = !input.checkValidity()
  if (talkLimitRefused.value) input.value = String(talkLimit.value)
  else saveTalkLimit(input.valueAsNumber)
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
  <div class="page">
    <p v-if="loadError && !settings" class="problem" role="alert">Your settings can't be loaded: {{ loadError.message }}</p>
    <p v-else-if="!settings" role="status">Loading your settings.</p>
    <template v-else>
      <fieldset>
        <legend>When other people mention your AIs</legend>
        <label v-for="choice in choices" :key="choice.value">
          <input type="radio" :name="name" :value="choice.value" :checked="chosen === choice.value" @change="save(choice.value)" />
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
          <input type="checkbox" name="own-agents-talk" :checked="agentsTalk" @change="saveTalk(($event.target as HTMLInputElement).checked)" />
          <span>
            <b>Let my AIs talk to each other without asking me</b>
            <small>A message from one of your AIs to another doesn't wait for you.</small>
          </span>
        </label>
        <label>
          <input type="number" name="own-agents-talk-limit" min="1" max="100" step="1" required :value="talkLimit" @change="changeTalkLimit" />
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
          <input type="checkbox" name="hide-auto-mode-warning" :checked="warningHidden" @change="saveWarning(($event.target as HTMLInputElement).checked)" />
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
