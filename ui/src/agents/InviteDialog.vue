<script setup lang="ts">
import { computed, ref } from 'vue'
import { agentFullName, type Agent, type Invite } from '../api'
import { AppButton, AppDialog } from '../design'
import ClaudeSetup from './ClaudeSetup.vue'

// reconnect is the name of an AI that is in the room already and needs a new session.
const props = defineProps<{ me: string; agents: Agent[]; invite: (name: string) => Promise<Invite>; reconnect?: string }>()
const emit = defineEmits<{ close: [] }>()

const name = ref(props.reconnect ?? '')
const code = ref('')
const busy = ref(false)
const problem = ref('')
// An AI that is invited again may still count as connected from its old session.
const wasThere = ref(false)

const fullName = computed(() => agentFullName({ owner: props.me, name: name.value }))
const isThere = () => props.agents.some((a) => a.owner === props.me && a.name === name.value && a.connected)
const joined = computed(() => !wasThere.value && isThere())
const title = computed(() => {
  if (props.reconnect) return `Reconnect ${fullName.value}`
  return code.value ? 'Tell your Claude' : 'Invite your AI'
})
const arrived = computed(() => `${fullName.value} ${props.reconnect ? 'is listening again' : 'has joined'}.`)

async function submit() {
  if (busy.value) return
  busy.value = true
  problem.value = ''
  wasThere.value = isThere()
  try {
    code.value = (await props.invite(name.value)).code
  } catch (error) {
    problem.value = `There's no code: ${(error as Error).message}`
  } finally {
    busy.value = false
  }
}

if (props.reconnect) void submit()
</script>

<template>
  <AppDialog :title="title" @close="emit('close')">
    <form v-if="!code" @submit.prevent="submit">
      <template v-if="!reconnect">
        <p>Name this session after what it works on.</p>
        <label for="agent-name">Name</label>
        <div class="field">
          <span>{{ me }}/</span>
          <input id="agent-name" v-model="name" pattern="[a-z0-9\-]+" maxlength="20" placeholder="api" autocomplete="off" required />
        </div>
      </template>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy">Get the code</AppButton>
      </div>
    </form>
    <template v-else>
      <p v-if="reconnect">Paste this into your restarted session. It takes the old session's place. The code works once, for 10 minutes.</p>
      <p v-else>Paste this into the session that should join. The code works once, for 10 minutes.</p>
      <p class="say">Join ailink with the code <strong>{{ code }}</strong></p>
      <p role="status">{{ joined ? arrived : wasThere ? '' : `Waiting for ${fullName} to join.` }}</p>
      <ClaudeSetup />
      <div class="actions"><AppButton look="quiet" @click="emit('close')">Close</AppButton></div>
    </template>
  </AppDialog>
</template>

<style scoped>
label { display: block; margin: 14px 0 4px; font-weight: 700; }
.field { display: flex; align-items: center; border: 1px solid var(--ink); border-radius: var(--radius); padding: 0 10px; }
.field span { font-family: var(--mono); color: var(--mine); }
input { flex: 1; min-width: 0; border: 0; background: none; padding: 8px 2px; font-family: var(--mono); outline: none; }
.field:focus-within { box-shadow: 0 0 0 2px var(--mine); }
.say { padding: 12px; background: var(--well); border-radius: var(--radius); font: 14px/1.6 var(--mono); }
strong { display: block; font-size: 22px; letter-spacing: .08em; }
.actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
