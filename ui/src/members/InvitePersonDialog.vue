<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { AppButton, AppDialog, AppDialogActions, AppLabel } from '../design'
import { useInvitePerson } from './useMembers'
import { usePeopleSuggestions } from './usePeopleSuggestions'

const props = defineProps<{ roomId: string }>()
const emit = defineEmits<{ close: [] }>()

const username = ref('')
const { listId, optionId, suggestions, open, chosen, follow, hide, pick, onKeydown } = usePeopleSuggestions(props.roomId, username)
// The name that the server didn't know. The question goes away once the name is changed.
const unknown = ref('')
const { mutate: invite, isPending: busy, error } = useInvitePerson(
  toRef(props, 'roomId'),
  () => emit('close'),
)
const asks = computed(() => unknown.value !== '' && unknown.value === username.value)
const problem = computed(() => error.value && `Nobody was invited: ${error.value.message}`)

function submit(anyway: boolean) {
  hide()
  if (busy.value) return
  const name = username.value
  // Here and not in useInvitePerson, because this runs once it is no longer busy. The
  // question would otherwise show while its button still does nothing.
  invite({ username: name, anyway }, { onSuccess: (invited) => { if (!invited) unknown.value = name } })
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
        role="combobox"
        aria-autocomplete="list"
        :aria-expanded="open"
        :aria-controls="listId"
        :aria-activedescendant="open && chosen >= 0 ? optionId(chosen) : undefined"
        @input="follow"
        @keydown="onKeydown"
      />
      <!-- A press on the list must not take the focus out of the field. The pointer alone
           chooses nothing, because Enter would then take a name that you didn't mean. -->
      <ul v-show="open" :id="listId" class="names" role="listbox" aria-label="Suggested people" @mousedown.prevent>
        <li
          v-for="(name, index) in suggestions"
          :id="optionId(index)"
          :key="name"
          role="option"
          :aria-selected="index === chosen"
          @click="pick(index)"
        >
          {{ name }}
        </li>
      </ul>
      <p class="unseen" role="status">
        {{ open ? `${suggestions.length === 1 ? '1 name' : `${suggestions.length} names`} suggested. Choose with the up and down arrows, then press Enter.` : '' }}
      </p>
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
.names { max-height: min(12em, 25vh); overflow: auto; list-style: none; margin: var(--space-tight) 0 0; padding: var(--space-tight) 0; border: 1px solid var(--rule); border-radius: var(--radius); }
.names li { padding: var(--space-tight) var(--space-medium); cursor: pointer; overflow-wrap: anywhere; }
.names li:hover { background: var(--well); }
.names li[aria-selected="true"] { background: var(--well); box-shadow: inset 3px 0 var(--mine); }
.unseen { position: absolute; width: 1px; height: 1px; margin: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
.question { margin-top: var(--space-large); border-left: 3px solid var(--wait); padding-left: var(--space-medium); overflow-wrap: anywhere; }
.question p { margin: 0 0 var(--space-small); }
.hint { margin: var(--space-tight) 0 0; color: var(--faded); font-size: var(--text-small); }
</style>
