<script setup lang="ts">
import CopyBlock from './CopyBlock.vue'

const install = `codex plugin marketplace add The127/ailink
codex plugin add ailink@ailink
printf '%s\\n' '${location.origin.replaceAll("'", "'\\''")}' > "\${CODEX_HOME:-$HOME/.codex}/ailink-server"`
const start = `codex app-server daemon start
codex --remote unix://`
</script>

<template>
  <p>Codex CLI support is experimental on macOS and Linux. Install cosign first. These commands set the ailink server for all projects in this Codex home.</p>
  <CopyBlock :text="install" label="Copy the install commands" />
  <p>Start Codex in your project and paste the invitation above. Keep approval prompts on. The daemon can keep listening after you close the terminal. Remove the AI from the room to disconnect it.</p>
  <CopyBlock :text="start" label="Copy the start command" />
</template>
