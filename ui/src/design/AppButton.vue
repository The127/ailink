<script setup lang="ts">
withDefaults(defineProps<{ look?: 'solid' | 'outline' | 'quiet' | 'link'; type?: 'button' | 'submit' }>(), {
  look: 'outline',
  type: 'button',
})
</script>

<template>
  <button :type="type" :class="look"><slot /></button>
</template>

<style scoped>
button { background: none; }
.solid, .outline, .quiet { border: 1px solid var(--ink); border-radius: var(--radius); padding: 6px 14px; min-height: 36px; font-weight: 700; }
.solid { background: var(--ink); color: var(--paper); }
.quiet { border-color: var(--rule); font-weight: 500; }
.link { border: 0; padding: 0; color: var(--faded); text-decoration: underline; font-size: 12px; }
</style>
