/**
 * Pure types of the memory capability: the vocabulary shared by the service
 * and the model-facing tools.
 * @module dsh-memory-bundle/types
 */

/** Classifies the kind of memory entry. */
export type MemoryType = 'fact' | 'preference' | 'entity' | 'relation'

/** A complete memory write request handed to {@link MemoryService.remember}. */
export interface MemoryInput {
  /** Memory key, conventionally `namespace.entity.attribute`. */
  key: string
  /** The stored value. */
  value: string
  /** Entry classification. */
  type: MemoryType
  /** Provenance label, e.g. a file path or `manual`. */
  source: string
  /** Confidence in `0..1`. */
  confidence: number
}

/** A single stored memory, as returned by reads. */
export interface MemoryEntry {
  key: string
  value: string
  type: MemoryType
  source: string
  confidence: number
  /** Epoch milliseconds when the entry was first written. */
  createdAt: number
  /** Epoch milliseconds of the last write. */
  updatedAt: number
}

/** Result of a successful {@link MemoryService.remember}. */
export interface RememberResult {
  /** `created` for a new key, `updated` for an existing key. */
  action: 'created' | 'updated'
  key: string
  value: string
}

/** Options narrowing {@link MemoryService.search}. */
export interface MemorySearchOptions {
  /** Only keys starting with this namespace prefix (`namespace.`). */
  namespace?: string
  /** Maximum results; non-positive or omitted means unbounded. */
  limit?: number
}

/** Options narrowing {@link MemoryService.context}. */
export interface MemoryContextOptions {
  /** Maximum results; non-positive or omitted means unbounded. */
  limit?: number
}
