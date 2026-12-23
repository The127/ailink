import { toValue, watchEffect, type MaybeRefOrGetter } from 'vue'

// useTabTitle keeps the browser tab's title on the open room.
export function useTabTitle(roomName: MaybeRefOrGetter<string | undefined>) {
  watchEffect(() => {
    const name = toValue(roomName)
    // The room comes first, because a narrow tab only shows the start.
    document.title = name ? `${name} · ailink` : 'ailink'
  })
}
