import { afterEach, describe, expect, it } from 'vitest'
import { Context } from '@deepseek-ai/cordis'
import { CallId } from '@deepseek-ai/dsh-llm'
import SystemPrompt from '@deepseek-ai/dsh-system-prompt'
import ToolRuntime from '@deepseek-ai/dsh-tools'
import { SqliteMemoryService } from '../src/service.ts'
import * as Memory from '../src/index.ts'

const contexts: Context[] = []

afterEach(async () => {
  for (const ctx of contexts.splice(0)) {
    await ctx.fiber?.dispose()
  }
})

describe('SqliteMemoryService', () => {
  it('creates, updates in place preserving createdAt, and rejects empty keys', () => {
    const ctx = new Context()
    contexts.push(ctx)
    const service = new SqliteMemoryService(ctx, ':memory:')
    const first = service.remember({ key: 'alpha.project.language', value: 'Go', type: 'fact', source: 'manual', confidence: 1 })
    expect(first).toEqual({ action: 'created', key: 'alpha.project.language', value: 'Go' })
    const before = service.search('go')[0]!
    const update = service.remember({ key: 'alpha.project.language', value: 'TypeScript', type: 'fact', source: 'manual', confidence: 0.9 })
    expect(update.action).toBe('updated')
    const after = service.search('typescript')[0]!
    expect(after.createdAt).toBe(before.createdAt)
    expect(after.updatedAt).toBeGreaterThanOrEqual(before.updatedAt)
    expect(() => service.remember({ key: '   ', value: 'x', type: 'fact', source: 's', confidence: 1 }))
      .toThrow(/non-empty/)
  })

  it('searches with namespace filter, limit, and key order', () => {
    const ctx = new Context()
    contexts.push(ctx)
    const service = new SqliteMemoryService(ctx, ':memory:')
    service.remember({ key: 'beta.c', value: 'Rust', type: 'fact', source: 's', confidence: 1 })
    service.remember({ key: 'alpha.a', value: 'Go', type: 'fact', source: 's', confidence: 1 })
    service.remember({ key: 'alpha.b', value: 'Hugo', type: 'fact', source: 's', confidence: 1 })
    expect(service.search('rust').map(e => e.key)).toEqual(['beta.c'])
    expect(service.search('', { namespace: 'alpha' }).map(e => e.key)).toEqual(['alpha.a', 'alpha.b'])
    expect(service.search('', { limit: 1 }).map(e => e.key)).toEqual(['alpha.a'])
  })

  it('lists context by exact topic and prefix', () => {
    const ctx = new Context()
    contexts.push(ctx)
    const service = new SqliteMemoryService(ctx, ':memory:')
    service.remember({ key: 'alpha.project.language', value: 'Go', type: 'fact', source: 's', confidence: 1 })
    service.remember({ key: 'alpha.project.owner', value: '张三', type: 'fact', source: 's', confidence: 1 })
    service.remember({ key: 'alpha', value: 'top', type: 'fact', source: 's', confidence: 1 })
    expect(service.context('alpha.project').map(e => e.key)).toEqual(['alpha.project.language', 'alpha.project.owner'])
    expect(service.context('alpha').map(e => e.key)).toEqual(['alpha', 'alpha.project.language', 'alpha.project.owner'])
    expect(service.context('nothing')).toEqual([])
  })
})

describe('memory plugin', () => {
  async function boot(): Promise<Context> {
    const ctx = new Context()
    contexts.push(ctx)
    await ctx.plugin(SystemPrompt)
    await ctx.plugin(ToolRuntime)
    await ctx.plugin(Memory, { path: ':memory:' })
    return ctx
  }

  function resultText(result: { content: { type: string; text?: string }[] }): string {
    return result.content.filter(block => block.type === 'text').map(block => block.text).join('')
  }

  it('registers the three tools and drives them end to end', async () => {
    const ctx = await boot()
    expect(ctx.tools.schemas().map(s => s.name)).toEqual(
      expect.arrayContaining(['memory_search', 'memory_remember', 'memory_context']),
    )

    const remember = await ctx.tools.execute({
      signal: new AbortController().signal,
      callId: CallId('remember'),
      name: 'memory_remember',
      arguments: { key: 'alpha.project.language', value: 'Go' },
    })
    expect(remember.isError).toBe(false)
    expect(resultText(remember)).toContain('created memory alpha.project.language = Go')

    const search = await ctx.tools.execute({
      signal: new AbortController().signal,
      callId: CallId('search'),
      name: 'memory_search',
      arguments: { query: 'go' },
    })
    expect(search.isError).toBe(false)
    expect(resultText(search)).toContain('alpha.project.language = Go')

    const context = await ctx.tools.execute({
      signal: new AbortController().signal,
      callId: CallId('context'),
      name: 'memory_context',
      arguments: { topic: 'alpha.project' },
    })
    expect(context.isError).toBe(false)
    expect(resultText(context)).toContain('language=Go')
  })

  it('rejects an out-of-range confidence at the model boundary', async () => {
    const ctx = await boot()
    const result = await ctx.tools.execute({
      signal: new AbortController().signal,
      callId: CallId('bad-confidence'),
      name: 'memory_remember',
      arguments: { key: 'k', value: 'v', confidence: 2 },
    })
    expect(result.isError).toBe(true)
    expect(resultText(result)).toContain('confidence')
  })
})
