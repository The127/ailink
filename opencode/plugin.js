import { readFile } from "node:fs/promises"
import { fileURLToPath } from "node:url"
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js"
import { connectRooms } from "./rooms.js"

export async function Ailink({ client }) {
  const launcher = fileURLToPath(new URL("../plugin/launch/ailink", import.meta.url))
  const data = fileURLToPath(new URL("../../ailink-data/", import.meta.url))
  return connectRooms(client, async () => {
    const server = (await readFile(data + "server", "utf8")).trim()
    return new StdioClientTransport({
      command: "sh",
      args: [launcher, "mcp", "-server", server],
      env: { CLAUDE_PLUGIN_DATA: data + "releases", AILINK_REQUIRE_SIGNATURE: "1" },
    })
  })
}
