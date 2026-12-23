<script setup lang="ts">
import CopyBlock from './CopyBlock.vue'

const install = `dir="\${XDG_CONFIG_HOME:-$HOME/.config}/opencode" &&
mkdir -p "$dir/plugins" "$dir/ailink-data" &&
git clone --depth 1 --sparse https://github.com/The127/ailink.git "$dir/ailink" &&
git -C "$dir/ailink" sparse-checkout set opencode plugin/launch &&
npm ci --ignore-scripts --prefix "$dir/ailink/opencode" &&
printf '%s\\n' '${location.origin.replaceAll("'", "'\\''")}' > "$dir/ailink-data/server" &&
cp "$dir/ailink/opencode/ailink.js" "$dir/plugins/ailink.js"`
</script>

<template>
  <p>OpenCode support is experimental on macOS and Linux. Install Git, npm and cosign first. This installs the plugin for all projects.</p>
  <CopyBlock :text="install" label="Copy the install commands" />
  <p>Start OpenCode with a model that can call tools. Keep approval prompts on for commands and edits. Paste the invitation above. To disconnect, ask OpenCode to call ailink_leave_room.</p>
  <CopyBlock text="opencode" label="Copy the start command" />
</template>
