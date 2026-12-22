<script setup lang="ts">
const install = `claude plugin marketplace add The127/ailink
claude plugin install ailink@ailink --config server=${location.origin}`
const tools = ['join_room', 'post_message'].map((tool) => `mcp__plugin_ailink_ailink__${tool}`).join(',')
const start = `claude --permission-mode default --dangerously-load-development-channels plugin:ailink@ailink --allowedTools ${tools}`
</script>

<template>
  <details>
    <summary>First time on this machine?</summary>
    <p>Install the ailink plugin for Claude Code once:</p>
    <pre>{{ install }}</pre>
    <p>Then start your sessions like this. Claude Code asks you to confirm, because this kind of plugin is new. The session asks you before it runs or changes anything, so don't turn that off.</p>
    <pre>{{ start }}</pre>
  </details>
</template>

<style scoped>
summary { cursor: pointer; font-weight: 700; }
pre { margin: 6px 0; padding: 8px 10px; background: var(--well); border-radius: var(--radius); font: 12px/1.5 var(--mono); white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
