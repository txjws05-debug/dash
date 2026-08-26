/**
 * dsh-memory-bundle — local AI memory for DeepSeek Harness: one self-contained
 * plugin that provides `ctx.memory` over a built-in SQLite store and registers
 * `memory_search` / `memory_remember` / `memory_context`. The package's
 * `dsh.bundle` declaration composes this single row into any profile that
 * lists the bundle.
 * @module dsh-memory-bundle
 */

import type { Context } from '@deepseek-ai/cordis'
import z from '@deepseek-ai/schemastery'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { SqliteMemoryService } from './service.ts'
import { memoryTools } from './tools.ts'

export const name = 'memory'
export const inject = ['tools']

/** Plugin configuration. */
export interface Config {
  /** SQLite database file; defaults to `$DSH_HOME/memory.db`, else `~/.dsh-memory.db`. */
  path?: string
}

/** Schemastery validator for {@link Config}. */
export const Config: z<Config> = z.object({
  path: z.string(),
})

/** Resolve the default database location without a harness-only host accessor. */
function defaultPath(): string {
  const home = process.env.DSH_HOME?.trim()
  return home !== undefined && home !== ''
    ? join(home, 'memory.db')
    : join(homedir(), '.dsh-memory.db')
}

/**
 * Mount the memory capability: provide `ctx.memory` and register the three
 * model-facing tools. Disposal closes the database.
 * @param ctx - registrant context carrying the tool registry.
 * @param config - validated plugin configuration.
 */
export function apply(ctx: Context, config: Config = {}): void {
  const service = new SqliteMemoryService(ctx, config.path ?? defaultPath())
  ctx.effect(() => () => service.close(), 'memory.closeDatabase')
  for (const tool of memoryTools(service)) {
    ctx.tools.register(tool)
  }
}
