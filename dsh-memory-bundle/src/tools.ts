/**
 * The model-facing Consumer of the memory capability: the three `memory_*`
 * tool definitions over one {@link MemoryService}.
 * @module dsh-memory-bundle/tools
 */

import { defineTool } from '@deepseek-ai/dsh-tools'
import type { MemoryService } from './service.ts'
import type { MemoryType } from './types.ts'

const MEMORY_TYPES = ['fact', 'preference', 'entity', 'relation'] as const

/** A search result row, as returned in the canonical tool value. */
interface SearchRow {
  key: string
  value: string
  source: string
  confidence: number
}

/** A context fact row, as returned in the canonical tool value. */
interface FactRow {
  key: string
  value: string
  confidence: number
}

/** Resolve model-omitted fields into a complete write request. */
function resolveRememberInput(raw: {
  key: string
  value: string
  type?: string
  source?: string
  confidence?: number
}): { key: string; value: string; type: MemoryType; source: string; confidence: number } {
  const key = raw.key.trim()
  if (key.length === 0) {
    throw new Error('memory_remember: `key` must be a non-empty string')
  }
  if (raw.value.trim().length === 0) {
    throw new Error('memory_remember: `value` must be a non-empty string')
  }
  const type = (raw.type ?? 'fact') as MemoryType
  const confidence = raw.confidence ?? 1
  if (!Number.isFinite(confidence) || confidence < 0 || confidence > 1) {
    throw new Error(`memory_remember: confidence must be in 0..1, got ${JSON.stringify(confidence)}`)
  }
  return {
    key,
    value: raw.value,
    type,
    source: raw.source?.trim() || 'manual',
    confidence,
  }
}

function renderSearchResults(results: SearchRow[]): string {
  if (results.length === 0) return 'No memories found.'
  return results.map(row => `${row.key} = ${row.value}`).join('\n')
}

/** Build the inline natural-language projection of a context listing. */
function renderContext(facts: FactRow[]): string {
  if (facts.length === 0) return 'No memories found for this topic.'
  const byNamespace = new Map<string, string[]>()
  for (const fact of facts) {
    const dot = fact.key.indexOf('.')
    const namespace = dot === -1 ? fact.key : fact.key.slice(0, dot)
    const rest = dot === -1 ? fact.key : fact.key.slice(dot + 1)
    const rows = byNamespace.get(namespace) ?? []
    rows.push(`${rest}=${fact.value}`)
    byNamespace.set(namespace, rows)
  }
  let out = ''
  for (const [namespace, rows] of byNamespace) {
    out += (out.length === 0 ? '' : '。') + `关于 ${namespace}: ${rows.join(', ')}`
  }
  return `${out}。`
}

/** The three model-facing tool definitions over one memory service. */
export function memoryTools(service: MemoryService): ReturnType<typeof defineTool>[] {
  return [
    defineTool({
      name: 'memory_search',
      description: 'Search the memory store by a case-insensitive substring over keys and values. '
        + 'Optionally limit to one namespace and cap the number of results.',
      parameters: {
        query: { type: 'string', required: true, description: 'Substring to match against memory keys and values.' },
        namespace: { type: 'string', description: 'Optional namespace; only keys with this prefix are considered.' },
        limit: { type: 'integer', description: 'Maximum results; defaults to 10.' },
      },
      output: {
        schema: {
          type: 'object',
          additionalProperties: false,
          properties: {
            results: {
              type: 'array',
              required: true,
              items: {
                type: 'object',
                additionalProperties: false,
                properties: {
                  key: { type: 'string', required: true },
                  value: { type: 'string', required: true },
                  source: { type: 'string', required: true },
                  confidence: { type: 'number', required: true },
                },
              },
            },
          },
        },
        render: (_args, value) => [{ type: 'text', text: renderSearchResults(value.results) }],
      },
      async execute(args) {
        const entries = service.search(args.query, {
          ...args.namespace !== undefined ? { namespace: args.namespace } : {},
          limit: args.limit ?? 10,
        })
        return {
          results: entries.map(entry => ({
            key: entry.key,
            value: entry.value,
            source: entry.source,
            confidence: entry.confidence,
          })),
        }
      },
    }),
    defineTool({
      name: 'memory_remember',
      description: 'Create or update one memory entry. If the key exists with a different value, '
        + 'it is updated in place and its original creation time is preserved.',
      parameters: {
        key: { type: 'string', required: true, description: 'Memory key in `namespace.entity.attribute` form.' },
        value: { type: 'string', required: true, description: 'The value to store.' },
        type: {
          type: 'string',
          enum: [...MEMORY_TYPES],
          description: 'Classification: fact, preference, entity, relation. Defaults to fact.',
        },
        source: { type: 'string', description: 'Provenance label; defaults to manual.' },
        confidence: { type: 'number', description: 'Confidence in 0..1; defaults to 1.' },
      },
      output: {
        schema: {
          type: 'object',
          additionalProperties: false,
          properties: {
            action: { type: 'string', required: true, enum: ['created', 'updated'] },
            key: { type: 'string', required: true },
            value: { type: 'string', required: true },
          },
        },
        render: (_args, value) => [{ type: 'text', text: `${value.action} memory ${value.key} = ${value.value}` }],
      },
      async execute(args) {
        const input = resolveRememberInput(args)
        return service.remember(input)
      },
    }),
    defineTool({
      name: 'memory_context',
      description: 'Return every memory under a namespace or key prefix as context, '
        + 'in both a natural-language projection and a key-value list.',
      parameters: {
        topic: { type: 'string', required: true, description: 'Namespace or key prefix, e.g. alpha.project.' },
        limit: { type: 'integer', description: 'Maximum results; defaults to unbounded.' },
      },
      output: {
        schema: {
          type: 'object',
          additionalProperties: false,
          properties: {
            context: { type: 'string', required: true },
            facts: {
              type: 'array',
              required: true,
              items: {
                type: 'object',
                additionalProperties: false,
                properties: {
                  key: { type: 'string', required: true },
                  value: { type: 'string', required: true },
                  confidence: { type: 'number', required: true },
                },
              },
            },
          },
        },
        render: (_args, value) => [{ type: 'text', text: value.context }],
      },
      async execute(args) {
        const entries = service.context(args.topic, {
          ...args.limit !== undefined ? { limit: args.limit } : {},
        })
        const facts = entries.map(entry => ({
          key: entry.key,
          value: entry.value,
          confidence: entry.confidence,
        }))
        return { context: renderContext(facts), facts }
      },
    }),
  ]
}
