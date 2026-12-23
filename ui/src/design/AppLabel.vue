<script setup lang="ts">
defineProps<{ for: string }>()
</script>

<template>
  <label :for="$props.for"><slot /></label>
</template>

<style scoped>
label { display: block; margin: 14px 0 4px; font-weight: 700; }
</style>
