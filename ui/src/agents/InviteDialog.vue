<script setup lang="ts">
import { computed, ref, toRef, useTemplateRef, watch } from 'vue'
import { agentFullName, type Agent } from '../api'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import AgentSetup from './AgentSetup.vue'
import { useInviteAgent } from './useAgents'

// reconnect is the name of an AI that is in the room already and needs a new session.
// With atOnce, it gets the code without another click.
const props = defineProps<{ roomId: string; me: string; agents: Agent[]; reconnect?: string; atOnce?: boolean }>()
const emit = defineEmits<{ close: [] }>()

const name = ref(props.reconnect ?? '')
const wantsSummary = ref(false)
const { mutate: invite, isPending: busy, error, data: invited } = useInviteAgent(toRef(props, 'roomId'))
const code = computed(() => invited.value?.code)
const problem = computed(() => error.value && `There's no code: ${error.value.message}`)
// An AI that is invited again may still count as connected from its old session.
const wasThere = ref(false)

const fullName = computed(() => agentFullName({ owner: props.me, name: name.value }))
const mine = computed(() => props.agents.find((a) => a.owner === props.me && a.name === name.value))
// A new session of an AI that is in the room already is a reconnect, which gets no summary.
const offersSummary = computed(() => !props.reconnect && !mine.value)
const isThere = () => mine.value?.connected ?? false
const joined = computed(() => !wasThere.value && isThere())
const title = computed(() => {
  if (props.reconnect) return `Reconnect ${fullName.value}`
  return code.value ? 'Tell your AI' : 'Invite your AI'
})
const arrived = computed(() => `${fullName.value} ${props.reconnect ? 'is listening again' : 'has joined'}.`)

// The form had the focus and is gone now. On the code, a screen reader reads it out.
const sayToAgent = useTemplateRef('sayToAgent')
watch(sayToAgent, (element) => element?.focus())

function submit() {
  if (busy.value) return
  wasThere.value = isThere()
  invite({ name: name.value, importSummary: offersSummary.value && wantsSummary.value })
}

if (props.atOnce) submit()
</script>

<template>
  <AppDialog :title="title" @close="emit('close')">
    <form v-if="!code" @submit.prevent="submit">
      <template v-if="!reconnect">
        <p>Name this session after what it works on.</p>
        <AppLabel for="agent-name">Name</AppLabel>
        <div class="field">
          <span>{{ me }}/</span>
          <input id="agent-name" v-model="name" pattern="[a-z0-9\-]+" maxlength="20" placeholder="api" autocomplete="off" required />
        </div>
        <template v-if="offersSummary">
          <label class="summary">
            <input v-model="wantsSummary" type="checkbox" aria-describedby="summary-warning" />
            <b>Import summary</b>
          </label>
          <p id="summary-warning" class="hint">
            When it joins, your AI posts what it's working on right away, without asking you again. Everyone in the room can read
            that, also people who are invited later. Your AI decides what goes in, so something private from your terminal can end
            up there.
          </p>
        </template>
      </template>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy">Get the code</AppButton>
      </AppDialogActions>
    </form>
    <template v-else>
      <p v-if="reconnect">Paste this into your restarted session. It takes the old session's place. The code works once, for 10 minutes.</p>
      <p v-else>Paste this into the session that should join. The code works once, for 10 minutes.</p>
      <p ref="sayToAgent" class="say" tabindex="-1">Join ailink with the code <strong>{{ code }}</strong></p>
      <p role="status">{{ joined ? arrived : wasThere ? '' : `Waiting for ${fullName} to join.` }}</p>
      <AgentSetup />
      <AppDialogActions><AppButton look="quiet" @click="emit('close')">Close</AppButton></AppDialogActions>
    </template>
  </AppDialog>
</template>

<style scoped>
.field { display: flex; align-items: center; border: 1px solid var(--ink); border-radius: var(--radius); padding: 0 var(--space-medium); }
.field span { font-family: var(--mono); color: var(--mine); }
.field input { flex: 1; min-width: 0; border: 0; background: none; padding: var(--space-small) var(--space-hair); font-family: var(--mono); outline: none; }
.field:focus-within { box-shadow: 0 0 0 2px var(--mine); }
.summary { display: flex; gap: var(--space-small); align-items: center; margin-top: var(--space-medium); padding: var(--space-tight) 0; }
.summary input { margin: 0; accent-color: var(--mine); }
.hint { margin: 0; color: var(--faded); font-size: var(--text-small); }
.say { padding: var(--space-medium); background: var(--well); border-radius: var(--radius); font: var(--text-body)/1.6 var(--mono); }
strong { display: block; font-size: var(--text-large); letter-spacing: .08em; }
</style>
