import assert from "node:assert/strict"
import { chmod, copyFile, cp, mkdir, mkdtemp, readdir, rm, symlink, writeFile } from "node:fs/promises"
import { createHash } from "node:crypto"
import { existsSync } from "node:fs"
import { tmpdir } from "node:os"
import { delimiter, join } from "node:path"
import { fileURLToPath, pathToFileURL } from "node:url"
import test from "node:test"

const repository = fileURLToPath(new URL("..", import.meta.url))
const program = `ailink_${process.platform}_${{ x64: "amd64", arm64: "arm64" }[process.arch]}`

// Installs the plugin in a folder of its own. The commands curl and cosign are
// replaced, so nothing leaves this machine.
async function install(t, { script, checksummed = script, cosign }) {
  const root = await mkdtemp(join(tmpdir(), "ailink-opencode-"))
  t.after(() => rm(root, { recursive: true, force: true }))
  const checkout = join(root, "ailink")
  const release = join(root, "release")
  const commands = join(root, "commands")
  for (const folder of [join(checkout, "opencode"), release, commands, join(root, "ailink-data")]) {
    await mkdir(folder, { recursive: true })
  }
  for (const file of await readdir(join(repository, "opencode"))) {
    if (file.endsWith(".js") || file === "package.json") {
      await copyFile(join(repository, "opencode", file), join(checkout, "opencode", file))
    }
  }
  await symlink(join(repository, "opencode", "node_modules"), join(checkout, "opencode", "node_modules"))
  await cp(join(repository, "plugin", "launch"), join(checkout, "plugin", "launch"), { recursive: true })
  await writeFile(join(root, "ailink-data", "server"), "http://localhost:1\n")

  const checksum = createHash("sha256").update(checksummed).digest("hex")
  await writeFile(join(release, program), script)
  await writeFile(join(release, "SHA256SUMS"), `${checksum}  ${program}\n`)
  await writeFile(join(release, "SHA256SUMS.sigstore.json"), "{}")

  const addCommand = async (name, body) => {
    await writeFile(join(commands, name), "#!/bin/sh\n" + body)
    await chmod(join(commands, name), 0o755)
  }
  // The launcher calls: curl -fsSL -o <file> <address>
  await addCommand("curl", `cp '${release}'/"\${4##*/}" "$3"\n`)
  if (cosign) await addCommand("cosign", cosign)
  const path = process.env.PATH
  t.after(() => { process.env.PATH = path })
  process.env.PATH = [
    commands,
    ...path.split(delimiter).filter((folder) => !existsSync(join(folder, "cosign"))),
  ].join(delimiter)

  const { default: plugin } = await import(pathToFileURL(join(checkout, "opencode", "plugin.js")))
  const tools = new Map()
  const cleanup = await plugin.setup({
    permission: { async assert() {} },
    tool: { async transform(callback) { callback({ add: (tool) => tools.set(tool.name, tool) }) } },
    event: { async *subscribe() {} },
  })
  t.after(cleanup)
  return () => tools.get("ailink_join_room").execute({ code: "invite" }, {
    sessionID: "session", agent: "agent", messageID: "message", id: "call", signal: t.signal,
  })
}

const neverRuns = "#!/bin/sh\necho 'the program ran' >&2\n"

test("a join says that cosign is missing", async (t) => {
  // arrange
  const joinRoom = await install(t, { script: neverRuns })

  // act and assert
  await assert.rejects(joinRoom, (error) => {
    assert.match(error.message, /Connection closed/)
    assert.match(error.message, /output of the ailink launcher/)
    assert.match(error.message, /^> .*cosign is not installed/m)
    assert.doesNotMatch(error.message, /the program ran/)
    return true
  })
})

test("a join says that the checksum is wrong", async (t) => {
  // arrange
  const joinRoom = await install(t, { script: neverRuns, checksummed: "something else", cosign: "exit 0\n" })

  // act and assert
  await assert.rejects(joinRoom, (error) => {
    assert.match(error.message, /^> .*doesn't match its checksum/m)
    assert.doesNotMatch(error.message, /the program ran/)
    return true
  })
})

test("a join says that the signature does not verify", async (t) => {
  // arrange
  const joinRoom = await install(t, { script: neverRuns, cosign: "echo 'no matching signatures' >&2\nexit 1\n" })

  // act and assert
  await assert.rejects(joinRoom, (error) => {
    assert.match(error.message, /^> no matching signatures$/m)
    assert.match(error.message, /^> .*did not verify/m)
    assert.doesNotMatch(error.message, /the program ran/)
    return true
  })
})

// More than a pipe holds, so the program blocks if nobody reads it.
const answersAfterMuchOutput = `#!${process.execPath}
const { writeSync } = require("node:fs")
const flood = () => { for (let i = 0; i < 50; i++) writeSync(2, "noise ".repeat(1000) + "\\n") }
require("node:readline").createInterface({ input: process.stdin }).on("line", (line) => {
  const { id, method, params } = JSON.parse(line)
  if (id === undefined) return
  flood()
  const result = method === "initialize"
    ? { protocolVersion: params.protocolVersion, capabilities: { tools: {} }, serverInfo: { name: "ailink", version: "1" } }
    : { content: [{ type: "text", text: "This code doesn't work" }], isError: params.arguments.code === "invite" }
  console.log(JSON.stringify({ jsonrpc: "2.0", id, result }))
})
`

test("a program that writes much keeps running, and its own errors stay as they are", async (t) => {
  // arrange
  t.mock.method(process.stderr, "write", () => true)
  const joinRoom = await install(t, { script: answersAfterMuchOutput, cosign: "exit 0\n" })

  // act and assert
  await assert.rejects(joinRoom, { message: "This code doesn't work" })
})
