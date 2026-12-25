import assert from "node:assert/strict"
import { PassThrough } from "node:stream"
import test from "node:test"
import { followOutput } from "./launcher-output.js"

function fixture() {
  const stderr = new PassThrough()
  const logged = []
  const output = followOutput(stderr, { write: (chunk) => logged.push(chunk) })
  return { stderr, output, logged: () => Buffer.concat(logged).toString() }
}

test("quotes only the last lines", async () => {
  // arrange
  const { stderr, output } = fixture()

  // act
  stderr.end("one\ntwo\nthree\nfour\n\nfive\nsix\n")

  // assert
  assert.equal(await output.quoteLastLines(), "> two\n> three\n> four\n> five\n> six")
})

test("no line leaves the quote or hides something", async () => {
  // arrange
  const { stderr, output } = fixture()

  // act
  stderr.end("\u001b[31mred\u001b[0m\rover\u2028next\u202eturned\u0000\u0007\n")

  // assert
  assert.equal(await output.quoteLastLines(), "> red\n> over\n> nextturned")
})

test("a long line is cut", async () => {
  // arrange
  const { stderr, output } = fixture()

  // act
  stderr.end("x".repeat(10_000))

  // assert
  assert.equal(await output.quoteLastLines(), "> " + "x".repeat(300))
})

test("everything still reaches the log, also after the lines were read", async () => {
  // arrange
  const { stderr, output, logged } = fixture()
  stderr.write("start\n")

  // act
  await output.quoteLastLines()
  const more = "y".repeat(200_000)
  stderr.end(more)
  await new Promise((resolve) => stderr.once("end", resolve))

  // assert
  assert.equal(logged(), "start\n" + more)
})
