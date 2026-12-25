<script setup lang="ts">
import { Trash2Icon } from '@lucide/vue'
import { computed } from 'vue'
import type { Room } from '../api'
import { AppButton, AppIcon, useAddress } from '../design'
import DeleteRoomDialog from './DeleteRoomDialog.vue'
import { useMembers } from './useMembers'

const props = defineProps<{ room: Room; me: string; leave: (roomId: string) => void }>()

const members = useMembers(props.room.id).data
const { shown: dialog, open, close } = useAddress('dialog')
const iManage = computed(() => members.value?.some(({ username, manages }) => manages && username === props.me) ?? false)
</script>

<template>
  <div v-if="iManage" class="delete">
    <AppButton look="quiet" @click="open('delete-room')"><AppIcon :icon="Trash2Icon" />Delete room</AppButton>
    <DeleteRoomDialog v-if="dialog === 'delete-room'" :room="room" :leave="leave" @close="close" />
  </div>
</template>

<style scoped>
.delete { display: grid; padding: 0 var(--space-large) var(--space-large); }
</style>
