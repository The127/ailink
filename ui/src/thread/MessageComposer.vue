<script setup lang="ts">
import { ImagePlusIcon, SendIcon } from '@lucide/vue'
import { computed, nextTick, ref, toRef, useId, useTemplateRef } from 'vue'
import { ApiError, isAgentName, type Agent, type Message } from '../api'
import { AppButton, AppIcon, settingsAddress, useVisibleHeight } from '../design'
import DictationButton from './DictationButton.vue'
import DictationNotes from './DictationNotes.vue'
import DraftImages from './DraftImages.vue'
import { useDraft, useDraftImages, useDraftReply } from './drafts'
import { addFiles, imageTypes } from './images'
import { continueList, type Edit } from './lists'
import { useDictation } from './useDictation'
import { useSuggestions } from './useSuggestions'
import { usePostMessage, type Sending } from './writeToThread'

const props = defineProps<{ roomId: string; me: string; agents: Agent[]; messages?: Message[] }>()

const draft = useDraft(props.roomId)
const reply = useDraftReply(props.roomId)
const images = useDraftImages(props.roomId)
const imageProblem = ref<string>()
const replyId = useId()
// It is missing while its part of the room isn't loaded.
const answered = computed(() => props.messages?.find((message) => message.id === reply.value?.messageId))
const { send, busy, error } = usePostMessage(toRef(props, 'roomId'), dropSent)
const problem = computed(() => error.value && `Your message wasn't sent: ${error.value.message}`)
// The server refuses a message for nothing else with this status.
const noImageSpace = computed(() => error.value instanceof ApiError && error.value.status === 409)
const visibleHeight = useVisibleHeight()
const box = useTemplateRef<HTMLTextAreaElement>('box')
const dictation = useDictation(draft, box, props.me)
const { listId, optionId, suggestions, open, chosen, follow, leave, choose, pick, onKeydown } = useSuggestions(
  draft,
  box,
  () => props.agents,
)

function submit() {
  const text = draft.value.trim()
  if (busy.value) return
  if (!text) {
    if (images.value.length) imageProblem.value = 'Write something to go with the images.'
    return
  }
  imageProblem.value = undefined
  // Words that arrive from now on would not be part of the message.
  dictation.discard()
  send({ text, replyTo: reply.value?.messageId, images: images.value })
}

// What you wrote or chose while the message was being sent stays.
function dropSent({ text, replyTo, images: sent }: Sending) {
  images.value = images.value.filter(({ key }) => !sent.some((image) => image.key === key))
  if (reply.value?.messageId === replyTo) reply.value = undefined
  const written = draft.value.trimStart()
  if (written.startsWith(text)) draft.value = written.slice(text.length).trimStart()
}

// Only a mention wakes an AI, so its name goes into the draft. A name that stands
// there alone came from the reply before.
function startReply({ id, author }: Message) {
  const onlyMention = reply.value && draft.value.trim() === `@${reply.value.author}`
  const written = onlyMention ? '' : draft.value
  reply.value = { messageId: id, author }
  draft.value = isAgentName(author) && !hasMention(written, author) ? `@${author} ${written}` : written
  void writeOn()
}

function cancelReply() {
  if (draft.value.trim() === `@${reply.value?.author}`) draft.value = ''
  reply.value = undefined
  void writeOn()
}

const hasMention = (text: string, name: string) => text.split(/\s+/).some((word) => word.replace(/[^\w-]+$/, '') === `@${name}`)

async function writeOn() {
  await nextTick()
  box.value?.focus()
  box.value?.setSelectionRange(draft.value.length, draft.value.length)
}

defineExpose({ startReply })

const picker = useTemplateRef<HTMLInputElement>('picker')

function add(files: File[]) {
  const added = addFiles(images.value, files)
  images.value = added.images
  imageProblem.value = added.problem
}

function addPicked() {
  add([...(picker.value?.files ?? [])])
  // Otherwise choosing the same file again would do nothing.
  if (picker.value) picker.value.value = ''
}

// Some programs put a picture of the text next to it. Then the text is meant.
function paste(event: ClipboardEvent) {
  const files = [...(event.clipboardData?.files ?? [])]
  if (files.length === 0 || event.clipboardData?.getData('text/plain')) return
  event.preventDefault()
  add(files)
}

// Without the first one, the browser would leave the page and open the file.
const holdsFiles = (event: DragEvent) => event.dataTransfer?.types.includes('Files')
function dragOver(event: DragEvent) {
  if (holdsFiles(event)) event.preventDefault()
}
function drop(event: DragEvent) {
  if (!holdsFiles(event)) return
  event.preventDefault()
  add([...event.dataTransfer!.files])
}

function describe(key: number, description: string) {
  images.value = images.value.map((image) => (image.key === key ? { ...image, description } : image))
}

function removeImage(key: number) {
  images.value = images.value.filter((image) => image.key !== key)
  imageProblem.value = undefined
  box.value?.focus()
}

function keydown(event: KeyboardEvent) {
  if (onKeydown(event) || event.key !== 'Enter') return
  // Shift makes a new line, and so does Enter while an input method is composing.
  if (event.isComposing) return
  if (event.shiftKey) return newLine(event)
  event.preventDefault()
  submit()
}

function newLine(event: KeyboardEvent) {
  const { value, selectionStart, selectionEnd } = box.value!
  if (open.value || selectionStart !== selectionEnd) return
  const edit = continueList(value, selectionStart)
  if (!edit) return
  event.preventDefault()
  applyEdit(box.value!, edit)
}

function applyEdit(textarea: HTMLTextAreaElement, { start, end, text }: Edit) {
  textarea.setSelectionRange(start, end)
  // Setting the value would empty the browser's undo history. Only this command
  // keeps it, which is why browsers still support it although it is deprecated.
  const applied = text ? document.execCommand?.('insertText', false, text) : document.execCommand?.('delete')
  if (applied) return
  textarea.setRangeText(text, start, end, 'end')
  textarea.dispatchEvent(new Event('input', { bubbles: true }))
}
</script>

<template>
  <form :style="{ '--visible-height': `${visibleHeight}px` }" @submit.prevent="submit" @dragover="dragOver" @drop="drop">
    <div class="box">
      <div v-if="reply" class="reply">
        <p :id="replyId">
          Replying to <b>{{ reply.author }}</b> <i v-if="answered?.deleted">This message was deleted.</i><template v-else>{{ answered?.text.slice(0, 140) }}</template>
        </p>
        <AppButton look="link" @click="cancelReply">Cancel reply</AppButton>
      </div>
      <!-- It keeps the textbox role: HTML allows no combobox role on a textarea. -->
      <textarea
        ref="box"
        v-model="draft"
        rows="2"
        aria-label="Message"
        :aria-describedby="reply ? replyId : undefined"
        aria-autocomplete="list"
        :aria-controls="listId"
        :aria-activedescendant="open ? optionId(chosen) : undefined"
        placeholder="Write to the room"
        @keydown="keydown"
        @paste="paste"
        @input="follow"
        @keyup="follow"
        @click="follow"
        @select="follow"
        @focus="follow"
        @blur="leave"
      />
      <!-- A press on the list must not take the focus out of the box. -->
      <ul v-show="open" :id="listId" class="names" role="listbox" aria-label="AIs in this room" @mousedown.prevent>
        <li
          v-for="(suggestion, index) in suggestions"
          :id="optionId(index)"
          :key="suggestion.name"
          role="option"
          :aria-selected="index === chosen"
          @mousemove="choose(index)"
          @click="pick(index)"
        >
          <span>{{ suggestion.name }}</span>
          <small v-if="!suggestion.connected">{{ ' ' }}Not connected</small>
        </li>
      </ul>
      <p class="unseen" role="status">
        {{ open ? `${suggestions.length === 1 ? '1 name' : `${suggestions.length} names`} suggested. Choose with the up and down arrows, then press Enter.` : '' }}
      </p>
      <DraftImages v-if="images.length" :images="images" @describe="describe" @remove="removeImage" />
      <DictationNotes :dictation="dictation" />
      <div class="row">
        <input ref="picker" type="file" hidden multiple :accept="imageTypes.join()" @change="addPicked">
        <AppButton look="quiet" @click="picker?.click()"><AppIcon :icon="ImagePlusIcon" />Add images</AppButton>
        <DictationButton :dictation="dictation" />
        <AppButton look="solid" type="submit" :disabled="busy"><AppIcon :icon="SendIcon" />Send</AppButton>
      </div>
    </div>
    <p v-if="imageProblem" class="problem" role="alert">{{ imageProblem }}</p>
    <p v-if="problem" class="problem" role="alert">{{ problem }}<template v-if="noImageSpace">. You can do that in <RouterLink :to="settingsAddress('images')">your images</RouterLink>.</template></p>
  </form>
</template>

<style scoped>
form { border-top: 1px solid var(--rule); padding: var(--space-medium) var(--space-wide) var(--space-medium); flex: none; }
.box { position: relative; border: 1px solid var(--ink); border-radius: var(--radius); }
.box:focus-within { box-shadow: 0 0 0 2px var(--mine); }
textarea { display: block; width: 100%; border: 0; background: none; resize: none; padding: var(--space-small) var(--space-medium) var(--space-tight); field-sizing: content; min-height: calc(2lh + var(--space-small) + var(--space-tight)); max-height: calc(var(--visible-height) * .4); outline: none; }
.reply { display: flex; align-items: center; justify-content: space-between; gap: var(--space-medium); padding: var(--space-small) var(--space-medium) 0; color: var(--faded); font-size: var(--text-small); }
.reply p { min-width: 0; margin: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.reply button { flex: none; min-height: 24px; }
.row { container-type: inline-size; display: flex; justify-content: flex-end; gap: var(--space-small); padding: var(--space-small); }
.names { position: absolute; bottom: calc(100% + var(--space-tight)); left: 0; z-index: 1; min-width: 16em; max-width: 100%; max-height: min(12em, var(--visible-height) * .25); overflow: auto; list-style: none; margin: 0; padding: var(--space-tight) 0; background: var(--sheet); border: 1px solid var(--ink); border-radius: var(--radius); }
.names li { display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-large); padding: var(--space-tight) var(--space-medium); cursor: pointer; }
.names li[aria-selected="true"] { background: var(--well); box-shadow: inset 3px 0 var(--mine); }
.names li span { font: 500 var(--text-small) var(--mono); overflow-wrap: anywhere; }
.names li small { color: var(--faded); }
.problem a { color: inherit; }
.unseen { position: absolute; width: 1px; height: 1px; margin: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
</style>
