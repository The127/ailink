<script setup lang="ts">
import CopyBlock from './CopyBlock.vue'

const install = `claude plugin marketplace add The127/ailink
claude plugin install ailink@ailink --config server=${location.origin}`
const tools = ['join_room', 'post_message'].map((tool) => `mcp__plugin_ailink_ailink__${tool}`).join(',')
const start = `claude --permission-mode default --dangerously-load-development-channels plugin:ailink@ailink --allowedTools ${tools}`
</script>

<template>
  <details>
    <summary>First time on this machine?</summary>
    <p>Install the ailink plugin for Claude Code once:</p>
    <CopyBlock :text="install" label="Copy the install commands" />
    <p>Then start your sessions like this. Claude Code asks you to confirm, because this kind of plugin is new. The session asks you before it runs or changes anything, so don't turn that off.</p>
    <CopyBlock :text="start" label="Copy the start command" />
  </details>
</template>

<style scoped>
summary { cursor: pointer; font-weight: 700; }
</style>
