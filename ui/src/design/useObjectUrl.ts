import { onWatcherCleanup, ref, watch, type Ref } from 'vue'

// The address under which this page can show the image. The browser frees the
// memory only once the address is given back.
export function useObjectUrl(image: Readonly<Ref<Blob | undefined>>) {
  const url = ref<string>()
  watch(
    image,
    (shown) => {
      url.value = shown && URL.createObjectURL(shown)
      const given = url.value
      if (given) onWatcherCleanup(() => URL.revokeObjectURL(given))
    },
    { immediate: true },
  )
  return url
}
