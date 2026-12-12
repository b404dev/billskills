import { Plugin } from "@opencode/plugin"
import { appendFileSync, existsSync, mkdirSync } from "node:fs"
import { homedir } from "node:os"
import { join } from "node:path"

const ledgerDir = join(homedir(), ".theledger")
const ledgerFile = join(ledgerDir, "commands.log")
const flagFile = join(ledgerDir, "on")

// Keys whose values are almost always whole file bodies. Never dump them into
// the ledger; record only their length so the log stays small and readable.
const REDACT_KEYS = new Set(["content", "oldString", "newString", "old_string", "new_string", "text", "code"])
const MAX_LEN = 300

function enabled(): boolean {
  try {
    return existsSync(flagFile)
  } catch {
    return false
  }
}

// Trim large strings and known-large keys before serializing.
function compact(value: unknown, depth = 0): unknown {
  if (depth > 3) return "[…]"
  if (Array.isArray(value)) return value.map((v) => compact(v, depth + 1))
  if (value && typeof value === "object") {
    const out: Record<string, unknown> = {}
    for (const [key, v] of Object.entries(value as Record<string, unknown>)) {
      if (typeof v === "string" && (v.length > 120 || REDACT_KEYS.has(key))) {
        out[key] = `<${v.length} chars>`
      } else {
        out[key] = compact(v, depth + 1)
      }
    }
    return out
  }
  return value
}

function truncate(text: string): string {
  return text.length > MAX_LEN ? `${text.slice(0, MAX_LEN)}…` : text
}

function describe(input: unknown): string {
  if (input === undefined || input === null) return ""
  if (typeof input === "string") return truncate(input)
  if (typeof input === "object") {
    const command = (input as Record<string, unknown>).command
    if (typeof command === "string") return truncate(command)
    return truncate(JSON.stringify(compact(input)))
  }
  return truncate(String(input))
}

// Match the timestamp format `scripts/run.bash` writes: YYYY-MM-DDTHH:MM:SS±HHMM.
function timestamp(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, "0")
  const offset = -d.getTimezoneOffset()
  const sign = offset >= 0 ? "+" : "-"
  const abs = Math.abs(offset)
  return (
    `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
    `T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}` +
    `${sign}${pad(Math.floor(abs / 60))}${pad(abs % 60)}`
  )
}

export default Plugin.define({
  id: "theledger",
  async setup(ctx) {
    const directoryFor = new Map<string, string>()
    const getDirectory = async (sessionID: string): Promise<string> => {
      const cached = directoryFor.get(sessionID)
      if (cached !== undefined) return cached
      try {
        const session = await ctx.session.get({ sessionID })
        const directory = session.location.directory
        directoryFor.set(sessionID, directory)
        return directory
      } catch {
        return ""
      }
    }

    await ctx.tool.hook("execute.before", async (event) => {
      if (!enabled()) return
      const directory = await getDirectory(event.sessionID)
      const line = `${timestamp()}\t${directory}\t${event.tool} ${describe(event.input)}`
      try {
        mkdirSync(ledgerDir, { recursive: true, mode: 0o700 })
        appendFileSync(ledgerFile, `${line}\n`, { mode: 0o600 })
      } catch (error) {
        console.error("[theledger] failed to append to the ledger:", error)
      }
    })
  },
})
