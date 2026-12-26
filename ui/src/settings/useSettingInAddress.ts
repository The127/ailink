import { watch, type Ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// Goes to the setting that the address names, like ?setting=images, once it is there.
// An element says with data-setting which one it is. The name leaves the address, so
// that the same link works again and a reload doesn't move the focus.
export function useSettingInAddress(container: Readonly<Ref<HTMLElement | null>>, ready: () => boolean) {
  const route = useRoute()
  const router = useRouter()

  watch(
    () => (ready() ? route.query.setting : undefined),
    async (name) => {
      if (!name) return
      const query = { ...route.query }
      delete query.setting
      await router.replace({ query })
      const settings = [...(container.value?.querySelectorAll<HTMLElement>('[data-setting]') ?? [])]
      const focus: FocusOptions & { focusVisible: boolean } = { focusVisible: true }
      // After a click, the browser wouldn't show where the focus is by itself.
      settings.find((element) => element.dataset.setting === name)?.focus(focus)
    },
    { immediate: true, flush: 'post' },
  )
}
