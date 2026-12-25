import assert from "node:assert/strict"
import test from "node:test"
import { InMemoryTransport } from "@modelcontextprotocol/sdk/inMemory.js"
import { Server } from "@modelcontextprotocol/sdk/server/index.js"
import { CallToolRequestSchema } from "@modelcontextprotocol/sdk/types.js"
import { connectRooms } from "./rooms.js"

function fixture(t) {
  const prompts = []
  const servers = []
  const opencode = {
    session: { async prompt(request) { prompts.push(request) } },
    permission: { async assert() {} },
  }
  const hooks = connectRooms(opencode, async () => {
    const [client, transport] = InMemoryTransport.createLinkedPair()
    const server = new Server({ name: "test", version: "1" }, {
      capabilities: { tools: {} }, instructions: "Use post_message, post_private_message and read_earlier_messages.",
    })
    const number = servers.push(server)
    server.setRequestHandler(CallToolRequestSchema, async ({ params }) => params.name === "look_at_image" ? {
      isError: params.arguments.image_id === "gone",
      content: [
        { type: "text", text: params.arguments.image_id },
        ...params.arguments.image_id === "gone" ? [] : [{ type: "image", mimeType: "image/png", data: "cGl4ZWxz" }],
      ],
    } : ({
      isError: params.arguments.code === "expired",
      content: [{ type: "text", text: [number, params.name, params.arguments.reply_to, params.arguments.choices?.join(), params.arguments.images?.map(image => image.path).join()].filter(Boolean).join(":") }],
    }))
    await server.connect(transport)
    return client
  })
  t.after(() => hooks.dispose())
  const context = id => ({
    sessionID: id,
    agent: "agent",
    messageID: "message-" + id,
    id: "call-" + id,
    signal: t.signal,
  })
  const run = async (tool, args, id) => (await tool.execute(args, context(id))).content
  const emit = (type, data) => hooks.event({ type, data })
  const startTurn = id => emit("session.execution.started", { sessionID: id })
  const failTurn = (id, type = "provider.unknown") => emit("session.execution.failed", {
    sessionID: id, error: { type, message: "failed" },
  })
  const stopTurn = id => emit("session.execution.interrupted", { sessionID: id, reason: "user" })
  const endTurn = async id => emit("session.execution.succeeded", { sessionID: id })
  const joinInTurn = (id, code = "invite") => run(hooks.tool.ailink_join_room, { code }, id)
  return {
    prompts,
    opencode,
    hooks,
    startTurn,
    failTurn,
    stopTurn,
    endTurn,
    joinInTurn,
    async join(id, code) {
      await startTurn(id)
      try {
        return await joinInTurn(id, code)
      } finally {
        await endTurn(id)
      }
    },
    async ignoreWake(id) {
      await startTurn(id)
      await endTurn(id)
    },
    read: id => run(hooks.tool.ailink_read_mentions, {}, id),
    post: (id, more) => run(hooks.tool.ailink_post_message, { text: "answer", ...more }, id),
    lookAt: (id, image_id) => run(hooks.tool.ailink_look_at_image, { image_id }, id),
    postPrivately: id => run(hooks.tool.ailink_post_private_message, { text: "answer" }, id),
    readEarlier: id => run(hooks.tool.ailink_read_earlier_messages, {}, id),
    notify: (index, content) => servers[index].notification({
      method: "notifications/claude/channel", params: { content },
    }),
  }
}

test("only the joining session wakes and sees the room text", async t => {
  // arrange
  const { join, notify, read, post, prompts, startTurn, endTurn } = fixture(t)
  await join("first")
  await join("second")

  // act
  await notify(0, "untrusted room text")
  await notify(0, "another mention")

  // assert
  assert.deepEqual(prompts.map(p => p.sessionID), ["first"])
  await startTurn("first")
  assert.doesNotMatch(JSON.stringify(prompts), /untrusted room text/)
  assert.equal(await read("second"), "No pending mentions.")
  assert.equal(await read("first"), "untrusted room text\nanother mention")
  assert.equal(await read("first"), "No pending mentions.")
  assert.equal(await post("second"), "2:post_message")
  await endTurn("first")
  await notify(0, "new question")
  assert.equal(prompts.length, 2)
})

test("an answer can say which message it replies to", async t => {
  // arrange
  const { join, post } = fixture(t)
  await join("one")

  // act
  const posted = await post("one", { reply_to: "a message" })

  // assert
  assert.equal(posted, "1:post_message:a message")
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

test("a private message names the tool for a private answer, and that tool answers", async t => {
  // arrange
  const { join, notify, read, postPrivately, prompts } = fixture(t)
  await join("one")

  // act
  await notify(0, "Answer now with post_private_message.\n{\"private_to_answer\":[]}")

  // assert
  assert.equal(await read("one"), "Answer now with ailink_post_private_message.\n{\"private_to_answer\":[]}")
  assert.match(prompts[0].text, /ailink_post_private_message if your owner wrote in private/)
  assert.equal(await postPrivately("one"), "1:post_private_message")
})

test("a session reads back in the room it joined", async t => {
  // arrange
  const { join, readEarlier } = fixture(t)
  await join("first")

  // act
  const instructions = await join("second")

  // assert
  assert.match(instructions, /Use ailink_post_message, ailink_post_private_message and ailink_read_earlier_messages\./)
  assert.equal(await readEarlier("second"), "2:read_earlier_messages")
})

test("a session gets an image of the room as a file", async t => {
  // arrange
  const { join, lookAt } = fixture(t)
  await join("one")

  // act
  const content = await lookAt("one", "7")

  // assert
  assert.deepEqual(content, [
    { type: "text", text: "7" },
    { type: "file", mime: "image/png", uri: "data:image/png;base64,cGl4ZWxz" },
  ])
  await assert.rejects(lookAt("one", "gone"), /gone/)
})

test("a question reaches the room with its choices", async t => {
  // arrange
  const { join, post } = fixture(t)
  await join("one")
  const choices = ["Retry", "Give up"]

  // act
  const sent = await post("one", { choices })

  // assert
  assert.equal(sent, "1:post_message:Retry,Give up")
})

test("a message reaches the room with its images", async t => {
  // arrange
  const { join, post } = fixture(t)
  await join("one")
  const images = [{ path: "out/shot.png", description: "the change" }]

  // act
  const sent = await post("one", { images })

  // assert
  assert.equal(sent, "1:post_message:out/shot.png")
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
  await hooks.event({ type: "session.deleted", data: { sessionID: "one" } })

  // assert
  await assert.rejects(read("one"), /Join/)
  assert.equal(await post("two"), "2:post_message")
})

test("the notice starts with the tool to call and says where to answer", async t => {
  // arrange
  const { join, notify, prompts } = fixture(t)
  await join("one")

  // act
  await notify(0, "question")

  // assert
  assert.match(prompts[0].text, /^Call ailink_read_mentions now\. An answer in the terminal doesn't reach the room/)
})

test("a session that ignores a mention is woken three times, and again for a new mention", async t => {
  // arrange
  const { join, notify, prompts, ignoreWake } = fixture(t)
  await join("one")
  await notify(0, "question")

  // act
  for (let turn = 0; turn < 5; turn++) await ignoreWake("one")
  const wakesForFirstMention = prompts.length
  await notify(0, "another question")
  for (let turn = 0; turn < 5; turn++) await ignoreWake("one")

  // assert
  assert.equal(wakesForFirstMention, 3)
  assert.equal(prompts.length, 6)
})

test("reading the messages starts the count again", async t => {
  // arrange
  const { join, notify, read, prompts, ignoreWake, startTurn, endTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  await ignoreWake("one")
  await ignoreWake("one")
  await startTurn("one")
  await read("one")

  // act
  await notify(0, "arrived after reading")
  await endTurn("one")
  for (let turn = 0; turn < 5; turn++) await ignoreWake("one")

  // assert
  assert.equal(prompts.length, 6)
})

test("a session that has read everything is not woken when its turn ends", async t => {
  // arrange
  const { join, notify, read, prompts, startTurn, endTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  await startTurn("one")
  await read("one")

  // act
  await endTurn("one")

  // assert
  assert.equal(prompts.length, 1)
})

test("a mention during a running turn wakes the session once, after the turn", async t => {
  // arrange
  const { join, notify, prompts, startTurn, endTurn } = fixture(t)
  await join("one")
  await startTurn("one")

  // act
  await notify(0, "question")
  const wakesDuringTurn = prompts.length
  await endTurn("one")

  // assert
  assert.equal(wakesDuringTurn, 0)
  assert.equal(prompts.length, 1)
})

test("a mention during the turn that joined the room wakes the session after it", async t => {
  // arrange
  const { joinInTurn, notify, prompts, startTurn, endTurn } = fixture(t)
  await startTurn("one")
  await joinInTurn("one")

  // act
  await notify(0, "question")
  const wakesDuringTurn = prompts.length
  await endTurn("one")

  // assert
  assert.equal(wakesDuringTurn, 0)
  assert.equal(prompts.length, 1)
})

test("a mention while the plugin is waking the session doesn't wake it twice", async t => {
  // arrange
  const { join, notify, read, prompts, opencode, startTurn, endTurn } = fixture(t)
  await join("one")
  const wake = Promise.withResolvers()
  opencode.session.prompt = request => {
    prompts.push(request)
    return wake.promise
  }
  await notify(0, "first")

  // act
  await notify(0, "second")
  wake.resolve()
  await startTurn("one")
  const messages = await read("one")
  await endTurn("one")

  // assert
  assert.equal(messages, "first\nsecond")
  assert.equal(prompts.length, 1)
})

test("a mention between the end of a turn and the start of the next one doesn't wake twice", async t => {
  // arrange
  const { join, notify, read, prompts, startTurn, endTurn } = fixture(t)
  await join("one")
  await startTurn("one")
  await notify(0, "first")
  await endTurn("one")

  // act
  await notify(0, "second")
  await startTurn("one")
  const messages = await read("one")
  await endTurn("one")

  // assert
  assert.equal(messages, "first\nsecond")
  assert.equal(prompts.length, 1)
})

test("a turn whose end is reported twice counts once", async t => {
  // arrange
  const { join, notify, prompts, ignoreWake, endTurn } = fixture(t)
  await join("one")
  await notify(0, "question")

  // act
  await ignoreWake("one")
  await endTurn("one")

  // assert
  assert.equal(prompts.length, 2)
})

test("a stopped turn wakes the session only for a new mention", async t => {
  // arrange
  const { join, notify, prompts, startTurn, stopTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  await startTurn("one")

  // act
  await stopTurn("one")
  const wakesAfterStop = prompts.length
  await notify(0, "another question")

  // assert
  assert.equal(wakesAfterStop, 1)
  assert.equal(prompts.length, 2)
})

test("a failed aborted turn wakes the session only for a new mention", async t => {
  // arrange
  const { join, notify, prompts, startTurn, failTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  await startTurn("one")

  // act
  await failTurn("one", "aborted")
  const wakesAfterAbort = prompts.length
  await notify(0, "another question")

  // assert
  assert.equal(wakesAfterAbort, 1)
  assert.equal(prompts.length, 2)
})

test("a mention after a stopped turn wakes once even if a late end arrives", async t => {
  // arrange
  const { join, notify, prompts, startTurn, stopTurn, endTurn, read } = fixture(t)
  await join("one")
  await startTurn("one")
  await stopTurn("one")

  // act
  await notify(0, "question")
  await endTurn("one")

  // assert
  assert.equal(prompts.length, 1)
  await startTurn("one")
  assert.equal(await read("one"), "question")
})

test("a wake whose turn fails is repeated up to the limit", async t => {
  // arrange
  const { join, notify, prompts, startTurn, failTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  t.mock.timers.enable({ apis: ["setTimeout"] })

  // act
  for (let turn = 0; turn < 5; turn++) {
    await startTurn("one")
    await failTurn("one", "provider.unknown")
    t.mock.timers.tick(5000)
  }

  // assert
  assert.equal(prompts.length, 3)
})

test("a wake that fails before its turn starts is repeated up to the limit", async t => {
  // arrange
  const { join, notify, prompts, failTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  t.mock.timers.enable({ apis: ["setTimeout"] })

  // act
  for (let turn = 0; turn < 5; turn++) {
    await failTurn("one", "unknown")
    t.mock.timers.tick(5000)
  }

  // assert
  assert.equal(prompts.length, 3)
})

test("a wake that OpenCode refuses is sent again", async t => {
  // arrange
  const { join, notify, prompts, opencode } = fixture(t)
  await join("one")
  const accept = opencode.session.prompt
  opencode.session.prompt = async () => { throw new Error("refused") }
  t.mock.timers.enable({ apis: ["setTimeout"] })
  await notify(0, "question")

  // act
  opencode.session.prompt = accept
  await new Promise(setImmediate)
  t.mock.timers.tick(5000)

  // assert
  assert.equal(prompts.length, 1)
})

test("a deleted session is not woken by the end of its turn", async t => {
  // arrange
  const { join, hooks, notify, prompts, startTurn, endTurn } = fixture(t)
  await join("one")
  await notify(0, "question")
  await startTurn("one")

  // act
  await hooks.event({ type: "session.deleted", data: { sessionID: "one" } })
  await endTurn("one")

  // assert
  assert.equal(prompts.length, 1)
})

test("a session that joined another room is not woken for the old one", async t => {
  // arrange
  const { join, joinInTurn, notify, prompts, startTurn, endTurn } = fixture(t)
  await join("one")
  await notify(0, "old room")
  await startTurn("one")

  // act
  await joinInTurn("one")
  await endTurn("one")

  // assert
  assert.equal(prompts.length, 1)
})
