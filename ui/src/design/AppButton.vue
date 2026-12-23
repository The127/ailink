<script setup lang="ts">
withDefaults(defineProps<{ look?: 'solid' | 'outline' | 'quiet' | 'link' | 'choice'; type?: 'button' | 'submit' }>(), {
  look: 'outline',
  type: 'button',
})
</script>

<template>
  <button :type="type" :class="look"><slot /></button>
</template>

<style scoped>
button { background: none; }
.solid, .outline, .quiet { border: 1px solid var(--ink); border-radius: var(--radius); padding: var(--space-tight) var(--space-large); min-height: 36px; font-weight: 700; }
.solid { background: var(--ink); color: var(--paper); }
.quiet { border-color: var(--rule); font-weight: 500; }
/* Round and light, unlike ailink's own buttons, because an AI wrote what is on it. */
.choice { max-width: 100%; min-height: 36px; padding: var(--space-tight) var(--space-large); overflow: clip; border: 1px solid var(--faded); border-radius: 18px; font-weight: 500; text-align: left; overflow-wrap: anywhere; }
.choice:hover { background: var(--well); }
.link { min-height: 24px; border: 0; padding: 0; color: var(--faded); text-decoration: underline; font-size: var(--text-small); }
</style>
