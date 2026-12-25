import { StringDecoder } from "node:string_decoder"

const keptCharacters = 4000
const shownLines = 5
const shownLineLength = 300
// The process has ended by then, but something it started can hold the stream.
const endDelay = 500

const colors = /\u001b\[[0-?]*[ -/]*[@-~]/g
const lineBreaks = /[\r\n\u2028\u2029]+/
const invisible = /[\p{Cc}\p{Cf}]/gu

// Reads what the launcher and the program write to stderr for as long as they
// run, because they block when nobody does. Everything still goes to the log.
export function followOutput(stderr, log = process.stderr) {
  const decoder = new StringDecoder("utf8")
  let kept = ""
  stderr.on("data", (chunk) => {
    log.write(chunk)
    kept = (kept + decoder.write(chunk)).slice(-keptCharacters)
  })
  const ended = new Promise((resolve) => stderr.once("end", resolve))

  return {
    // Every line is quoted, because the text ends up in front of the model.
    async quoteLastLines() {
      await Promise.race([ended, new Promise((resolve) => setTimeout(resolve, endDelay))])
      return kept
        .replace(colors, "")
        .split(lineBreaks)
        .map((line) => line.replace(/\t/g, " ").replace(invisible, "").trim())
        .filter(Boolean)
        .slice(-shownLines)
        .map((line) => "> " + line.slice(0, shownLineLength).toWellFormed())
        .join("\n")
    },
  }
}
