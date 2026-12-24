<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useInvitePerson } from './useMembers'

const props = defineProps<{ roomId: string }>()
const emit = defineEmits<{ close: [] }>()

const username = ref('')
// The name that the server didn't know. The question goes away once the name is changed.
const unknown = ref('')
const { mutate: invite, isPending: busy, error } = useInvitePerson(
  toRef(props, 'roomId'),
  () => emit('close'),
  (name) => (unknown.value = name),
)
const asks = computed(() => unknown.value !== '' && unknown.value === username.value)
const problem = computed(() => error.value && `Nobody was invited: ${error.value.message}`)

function submit(anyway: boolean) {
  if (!busy.value) invite({ username: username.value, anyway })
}
</script>

<template>
  <AppDialog title="Invite someone" @close="emit('close')">
    <form @submit.prevent="submit(false)">
      <p>They can read all that was said here, also before they came.</p>
      <AppLabel for="person-username">Username</AppLabel>
      <input
        id="person-username"
        v-model.trim="username"
        pattern="[a-zA-Z0-9_.\-]+"
        autocapitalize="none"
        autocomplete="off"
        spellcheck="false"
        aria-describedby="person-hint"
        required
      />
      <p id="person-hint" class="hint">Check the spelling, because whoever has this name gets in.</p>
      <div v-if="asks" class="question" role="alert">
        <p>Nobody called {{ unknown }} has used ailink yet. If the name is right, they get in once they log in with it.</p>
        <!-- A button of its own, so that pressing Enter twice doesn't skip the question. -->
        <AppButton @click="submit(true)">Invite {{ unknown }} anyway</AppButton>
      </div>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <AppDialogActions>
        <AppButton look="quiet" @click="emit('close')">Cancel</AppButton>
        <AppButton look="solid" type="submit" :disabled="busy">Invite</AppButton>
      </AppDialogActions>
    </form>
  </AppDialog>
</template>

<style scoped>
input { width: 100%; border: 1px solid var(--ink); border-radius: var(--radius); background: none; padding: var(--space-small) var(--space-medium); }
.question { margin-top: var(--space-large); border-left: 3px solid var(--wait); padding-left: var(--space-medium); overflow-wrap: anywhere; }
.question p { margin: 0 0 var(--space-small); }
.hint { margin: var(--space-tight) 0 0; color: var(--faded); font-size: var(--text-small); }
</style>
