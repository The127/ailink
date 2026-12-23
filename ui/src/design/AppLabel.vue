<script setup lang="ts">
defineProps<{ for: string }>()
</script>

<template>
  <label :for="$props.for"><slot /></label>
</template>

<style scoped>
label { display: block; margin: var(--space-large) 0 var(--space-tight); font-weight: 700; }
</style>
