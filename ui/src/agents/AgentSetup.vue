<script setup lang="ts">
import { ref } from 'vue'
import ClaudeSetup from './ClaudeSetup.vue'
import CodexSetup from './CodexSetup.vue'
import OpenCodeSetup from './OpenCodeSetup.vue'

const tool = ref('Claude Code')
</script>

<template>
  <details>
    <summary>First time on this machine?</summary>
    <fieldset>
      <legend>Which tool are you using?</legend>
      <label v-for="name in ['Claude Code', 'Codex CLI', 'OpenCode']" :key="name">
        <input v-model="tool" type="radio" name="agent-tool" :value="name" />
        {{ name }}
      </label>
    </fieldset>
    <ClaudeSetup v-if="tool === 'Claude Code'" />
    <CodexSetup v-else-if="tool === 'Codex CLI'" />
    <OpenCodeSetup v-else />
  </details>
</template>

<style scoped>
summary { padding: var(--space-hair) 0; cursor: pointer; font-weight: 700; }
fieldset { display: flex; flex-wrap: wrap; gap: var(--space-small); border: 0; padding: 0; margin: var(--space-medium) 0; }
legend { padding: 0; margin-bottom: var(--space-small); }
label { display: flex; align-items: center; gap: var(--space-small); padding: var(--space-small) var(--space-medium); border: 1px solid var(--rule); border-radius: var(--radius); cursor: pointer; }
label:has(:checked) { border-color: var(--mine); color: var(--mine); }
input { margin: 0; accent-color: var(--mine); }
</style>
