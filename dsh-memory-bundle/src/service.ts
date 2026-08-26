/**
 * The memory capability: the `ctx.memory` Service Definition and its
 * SQLite-backed provider over the built-in `node:sqlite` module (no native
 * deps, no external storage service).
 * @module dsh-memory-bundle/service
 */

import { Service } from '@deepseek-ai/cordis'
import type { Context } from '@deepseek-ai/cordis'
import { DatabaseSync } from 'node:sqlite'
import { mkdirSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import type {
  MemoryContextOptions,
  MemoryEntry,
  MemoryInput,
  MemorySearchOptions,
  RememberResult,
} from './types.ts'

export type {
  MemoryContextOptions,
  MemoryEntry,
  MemoryInput,
  MemorySearchOptions,
  MemoryType,
  RememberResult,
} from './types.ts'

declare module '@deepseek-ai/cordis' {
  interface Context {
    memory: MemoryService
  }
}

/**
 * Abstract structured-memory service registered as `ctx.memory`. One provider
 * is composed per context; loading a second throws (Cordis' standard
 * duplicate-service behavior).
 *
 * Implementations must honor these semantics:
 * - {@link remember} creates a new entry for an unseen key and updates an
 *   existing one, preserving its `createdAt`. `key` is trimmed and must be
 *   non-empty; `confidence` must lie in `0..1`.
 * - {@link search} matches `query` case-insensitively against keys and values
 *   and returns entries ordered by key.
 * - {@link context} returns every entry whose key equals `topic` or starts
 *   with `topic + '.'`.
 */
export abstract class MemoryService extends Service {
  constructor(ctx: Context) {
    super(ctx, 'memory')
  }

  /** Create or update one memory entry durably. */
  abstract remember(entry: MemoryInput): RememberResult

  /** Search entries by a case-insensitive substring over keys and values. */
  abstract search(query: string, options?: MemorySearchOptions): MemoryEntry[]

  /** List entries under a namespace or key prefix. */
  abstract context(topic: string, options?: MemoryContextOptions): MemoryEntry[]
}

/** One stored row, as read from the medium. */
interface MemoryRow {
  key: string
  value: string
  type: string
  source: string
  confidence: number
  created_at: number
  updated_at: number
}

/** Trim a memory key to its canonical form; the durable write rejects empty keys. */
function normalizeKey(key: string): string {
  const trimmed = key.trim()
  if (trimmed.length === 0) {
    throw new Error('memory: key must be a non-empty string')
  }
  return trimmed
}

/**
 * The memory service over one SQLite database file. Synchronous reads and
 * writes through `node:sqlite`; `:memory:` opens a throwaway in-process
 * database (tests).
 */
export class SqliteMemoryService extends MemoryService {
  private readonly db: DatabaseSync

  /**
   * @param ctx - registrant context; the service self-registers as `ctx.memory`.
   * @param dbPath - SQLite file path or `:memory:`; missing parent directories are created.
   */
  constructor(ctx: Context, dbPath: string) {
    super(ctx)
    if (dbPath !== ':memory:') {
      const target = resolve(dbPath)
      mkdirSync(dirname(target), { recursive: true })
      dbPath = target
    }
    this.db = new DatabaseSync(dbPath)
    this.db.exec('PRAGMA journal_mode = WAL')
    this.db.exec(`
      CREATE TABLE IF NOT EXISTS memories (
        key        TEXT PRIMARY KEY,
        value      TEXT NOT NULL,
        type       TEXT NOT NULL,
        source     TEXT NOT NULL,
        confidence REAL NOT NULL,
        created_at INTEGER NOT NULL,
        updated_at INTEGER NOT NULL
      ) STRICT
    `)
  }

  /** Close the database. Idempotent enough for plugin disposal. */
  close(): void {
    this.db.close()
  }

  remember(entry: MemoryInput): RememberResult {
    const key = normalizeKey(entry.key)
    const now = Date.now()
    const existing = this.getRow(key)
    if (existing === undefined) {
      this.db.prepare(
        'INSERT INTO memories (key, value, type, source, confidence, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)',
      ).run(key, entry.value, entry.type, entry.source, entry.confidence, now, now)
      return { action: 'created', key, value: entry.value }
    }
    this.db.prepare(
      'UPDATE memories SET value = ?, type = ?, source = ?, confidence = ?, updated_at = ? WHERE key = ?',
    ).run(entry.value, entry.type, entry.source, entry.confidence, now, key)
    return { action: 'updated', key, value: entry.value }
  }

  search(query: string, options: MemorySearchOptions = {}): MemoryEntry[] {
    const clauses: string[] = []
    const args: (string | number)[] = []
    if (options.namespace !== undefined) {
      clauses.push('key LIKE ?')
      args.push(options.namespace + '.%')
    }
    if (query !== '') {
      clauses.push('(key LIKE ? OR value LIKE ?)')
      const pattern = `%${query}%`
      args.push(pattern, pattern)
    }
    const where = clauses.length > 0 ? ` WHERE ${clauses.join(' AND ')}` : ''
    const limit = options.limit !== undefined && options.limit > 0 ? ' LIMIT ?' : ''
    if (limit !== '') args.push(options.limit!)
    return this.rows(`SELECT key, value, type, source, confidence, created_at, updated_at FROM memories${where} ORDER BY key${limit}`, args)
  }

  context(topic: string, options: MemoryContextOptions = {}): MemoryEntry[] {
    const args: (string | number)[] = [topic, topic + '.%']
    const limit = options.limit !== undefined && options.limit > 0 ? ' LIMIT ?' : ''
    if (limit !== '') args.push(options.limit!)
    return this.rows(
      `SELECT key, value, type, source, confidence, created_at, updated_at FROM memories WHERE key = ? OR key LIKE ? ORDER BY key${limit}`,
      args,
    )
  }

  private getRow(key: string): MemoryRow | undefined {
    return this.db.prepare(
      'SELECT key, value, type, source, confidence, created_at, updated_at FROM memories WHERE key = ?',
    ).get(key) as unknown as MemoryRow | undefined
  }

  private rows(sql: string, args: (string | number)[]): MemoryEntry[] {
    const rows = this.db.prepare(sql).all(...args) as unknown as MemoryRow[]
    return rows.map(row => ({
      key: row.key,
      value: row.value,
      type: row.type as MemoryEntry['type'],
      source: row.source,
      confidence: row.confidence,
      createdAt: row.created_at,
      updatedAt: row.updated_at,
    }))
  }
}
