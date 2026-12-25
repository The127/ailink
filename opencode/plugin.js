import { readFile } from "node:fs/promises"
import { fileURLToPath } from "node:url"
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js"
import { connectRooms } from "./rooms.js"

// OpenCode V2 loads the default export and calls setup with the plugin context.
export default {
  id: "ailink",
  async setup(ctx) {
    const launcher = fileURLToPath(new URL("../plugin/launch/ailink", import.meta.url))
    const data = fileURLToPath(new URL("../../ailink-data/", import.meta.url))
    const rooms = connectRooms(ctx, async () => {
      const server = (await readFile(data + "server", "utf8")).trim()
      return new StdioClientTransport({
        command: "sh",
        args: [launcher, "mcp", "-server", server],
        env: { CLAUDE_PLUGIN_DATA: data + "releases", AILINK_REQUIRE_SIGNATURE: "1" },
        stderr: "pipe",
      })
    })

    await ctx.tool.transform((editor) => {
      for (const tool of Object.values(rooms.tool)) editor.add(tool)
    })

    const controller = new AbortController()
    void (async () => {
      try {
        for await (const event of ctx.event.subscribe({
          types: [
            "session.execution.started",
            "session.execution.succeeded",
            "session.execution.failed",
            "session.execution.interrupted",
            "session.deleted",
          ],
          signal: controller.signal,
        })) {
          await rooms.event(event)
        }
      } catch (error) {
        if (!controller.signal.aborted) console.error(error)
      }
    })()

    return async () => {
      controller.abort()
      await rooms.dispose()
    }
  },
}
