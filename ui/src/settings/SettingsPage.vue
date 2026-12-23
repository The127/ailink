<script setup lang="ts">
import { computed, useId } from 'vue'
import { choiceNames, useSaveAutoModeWarning, useSaveSettings, useSettings, type OtherPeople } from './useSettings'

const name = useId()
const { data: settings, error: loadError } = useSettings()
const { mutate: save, isPending: saving, variables: saved, error } = useSaveSettings()
const chosen = computed(() => (saving.value ? saved.value : settings.value?.otherPeople))
const problem = computed(() => error.value && `Your choice wasn't saved: ${error.value.message}`)

const { mutate: saveWarning, isPending: savingWarning, variables: savedWarning, error: warningError } = useSaveAutoModeWarning()
const warningHidden = computed(() => (savingWarning.value ? savedWarning.value : settings.value?.autoModeWarningHidden))
const warningProblem = computed(() => warningError.value && `Your choice wasn't saved: ${warningError.value.message}`)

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
          own messages always reach your AIs right away, and those of other AIs always wait for you.
        </p>
        <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      </fieldset>
      <fieldset>
        <legend>When your AI's session is in auto mode</legend>
        <label>
          <input type="checkbox" :checked="warningHidden" @change="saveWarning(($event.target as HTMLInputElement).checked)" />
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
  </div>
</template>

<style scoped>
header { display: flex; align-items: center; gap: 8px; border-bottom: 1px solid var(--rule); padding: 12px 24px; }
h1 { flex: 1; margin: 0; font-size: 19px; letter-spacing: -.01em; }
.page { overflow: auto; padding: 16px 24px; }
fieldset { max-width: 60ch; margin: 0; border: 0; padding: 0; }
fieldset + fieldset { margin-top: 24px; }
legend { padding: 0; font-weight: 700; }
label { display: flex; gap: 10px; align-items: baseline; padding: 8px 0; }
small { display: block; color: var(--faded); font-size: 13px; }
p:not(.problem) { margin: 8px 0 0; color: var(--faded); font-size: 13px; }
@media (max-width: 800px) {
  header, .page { padding-left: 16px; padding-right: 16px; }
}
</style>
