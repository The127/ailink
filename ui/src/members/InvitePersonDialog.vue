<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useInvitePerson } from './useMembers'

const props = defineProps<{ roomId: string }>()
const emit = defineEmits<{ close: [] }>()

const username = ref('')
const { mutate: invite, isPending: busy, error } = useInvitePerson(toRef(props, 'roomId'), () => emit('close'))
const problem = computed(() => error.value && `Nobody was invited: ${error.value.message}`)

function submit() {
  if (!busy.value) invite(username.value)
}
</script>

<template>
  <AppDialog title="Invite someone" @close="emit('close')">
    <form @submit.prevent="submit">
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
      <p id="person-hint" class="hint">Check the spelling. ailink can't tell whether anyone has this name.</p>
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
.hint { margin: var(--space-tight) 0 0; color: var(--faded); font-size: var(--text-small); }
</style>
