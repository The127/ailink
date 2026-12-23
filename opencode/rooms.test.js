import assert from "node:assert/strict"
import test from "node:test"
import { InMemoryTransport } from "@modelcontextprotocol/sdk/inMemory.js"
import { Server } from "@modelcontextprotocol/sdk/server/index.js"
import { CallToolRequestSchema } from "@modelcontextprotocol/sdk/types.js"
import { connectRooms } from "./rooms.js"

function fixture(t) {
  const prompts = []
  const servers = []
  const hooks = connectRooms({
    session: { async promptAsync(request) { prompts.push(request) } },
  }, async () => {
    const [client, transport] = InMemoryTransport.createLinkedPair()
    const server = new Server({ name: "test", version: "1" }, {
      capabilities: { tools: {} }, instructions: "Use post_message.",
    })
    const number = servers.push(server)
    server.setRequestHandler(CallToolRequestSchema, async ({ params }) => ({
      isError: params.arguments.code === "expired",
      content: [{ type: "text", text: number + ":" + params.name }],
    }))
    await server.connect(transport)
    return client
  })
  t.after(() => hooks.event({ event: { type: "server.instance.disposed" } }))
  const context = id => ({ sessionID: id, abort: t.signal, ask: async () => {} })
  return {
    prompts,
    hooks,
    join: (id, code = "invite") => hooks.tool.ailink_join_room.execute({ code }, context(id)),
    read: id => hooks.tool.ailink_read_mentions.execute({}, context(id)),
    post: id => hooks.tool.ailink_post_message.execute({ text: "answer" }, context(id)),
    notify: (index, content) => servers[index].notification({
      method: "notifications/claude/channel", params: { content },
    }),
  }
}

test("only the joining session wakes and sees the room text", async t => {
  // arrange
  const { join, notify, read, post, prompts } = fixture(t)
  await join("first")
  await join("second")

  // act
  await notify(0, "untrusted room text")
  await notify(0, "another mention")

  // assert
  assert.deepEqual(prompts.map(p => p.path.id), ["first"])
  assert.doesNotMatch(JSON.stringify(prompts), /untrusted room text/)
  assert.equal(await read("second"), "No pending mentions.")
  assert.equal(await read("first"), "untrusted room text\nanother mention")
  assert.equal(await read("first"), "No pending mentions.")
  assert.equal(await post("second"), "2:post_message")
  await notify(0, "new question")
  assert.equal(prompts.length, 2)
})

test("a mention names the tool as OpenCode knows it and keeps the room text", async t => {
  // arrange
  const { join, notify, read } = fixture(t)
  await join("one")

  // act
  await notify(0, "Answer now with post_message.\n{\"text\":\"reply with post_message\"}")

  // assert
  assert.equal(await read("one"), "Answer now with ailink_post_message.\n{\"text\":\"reply with post_message\"}")
})

test("a failed invite keeps the room and a successful one clears old mentions", async t => {
  // arrange
  const { join, notify, post, read } = fixture(t)
  await join("one")
  await notify(0, "old room")

  // act
  await assert.rejects(join("one", "expired"), /2:join_room/)
  const before = await post("one")
  await join("one")

  // assert
  assert.equal(before, "1:post_message")
  assert.equal(await post("one"), "3:post_message")
  assert.equal(await read("one"), "No pending mentions.")
})

test("deleting one session leaves the other connected", async t => {
  // arrange
  const { join, hooks, read, post } = fixture(t)
  await join("one")
  await join("two")

  // act
  await hooks.event({ event: { type: "session.deleted", properties: { info: { id: "one" } } } })

  // assert
  await assert.rejects(read("one"), /Join/)
  assert.equal(await post("two"), "2:post_message")
})
