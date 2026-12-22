<script setup lang="ts">
withDefaults(defineProps<{ look?: 'solid' | 'outline' | 'quiet'; type?: 'button' | 'submit' }>(), {
  look: 'outline',
  type: 'button',
})
</script>

<template>
  <button :type="type" :class="['button', look]"><slot /></button>
</template>

<style scoped>
.button { border: 1px solid var(--ink); border-radius: var(--radius); padding: 6px 14px; min-height: 36px; background: none; font-weight: 700; }
.solid { background: var(--ink); color: var(--paper); }
.quiet { border-color: var(--rule); font-weight: 500; }
</style>
