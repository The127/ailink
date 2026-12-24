import assert from "node:assert/strict"
import test from "node:test"
import plugin from "./plugin.js"

test("exports an OpenCode V2 plugin definition", () => {
  // arrange and act
  const definition = plugin

  // assert
  assert.equal(definition.id, "ailink")
  assert.equal(typeof definition.setup, "function")
})

test("setup registers the room tools and stops listening on cleanup", async () => {
  // arrange
  const tools = new Map()
  let types
  let signal
  const ctx = {
    tool: {
      async transform(callback) {
        callback({
          add(tool) {
            tools.set(tool.name, tool)
          },
        })
      },
    },
    event: {
      subscribe(options) {
        types = options.types
        signal = options.signal
        return (async function* () {
          await new Promise((resolve) => options.signal.addEventListener("abort", resolve, { once: true }))
        })()
      },
    },
  }

  // act
  const cleanup = await plugin.setup(ctx)

  // assert
  assert.deepEqual([...tools.keys()], [
    "ailink_join_room",
    "ailink_read_mentions",
    "ailink_post_message",
    "ailink_post_private_message",
    "ailink_read_earlier_messages",
    "ailink_look_at_image",
    "ailink_leave_room",
  ])
  assert.deepEqual(types, [
    "session.execution.started",
    "session.execution.succeeded",
    "session.execution.failed",
    "session.execution.interrupted",
    "session.deleted",
  ])
  await cleanup()
  assert.equal(signal.aborted, true)
})
