/**
 * Cursor CLI Model IDs
 * Reference: https://cursor.com/docs/models (Feb 2026)
 *
 * All Cursor model IDs use 'cursor-' prefix for consistent provider routing.
 * This prevents naming collisions (e.g., cursor-gpt-5.2 vs codex-gpt-5.2).
 */
export type CursorModelId =
  | 'cursor-auto' // Auto-select best model
  | 'cursor-composer-1.5' // Cursor Composer 1.5 agent model
  | 'cursor-sonnet-4.5' // Claude Sonnet 4.5
  | 'cursor-sonnet-4.5-thinking' // Claude Sonnet 4.5 with extended thinking
  | 'cursor-opus-4.6' // Claude Opus 4.6 (latest)
  | 'cursor-opus-4.6-thinking' // Claude Opus 4.6 with extended thinking
  | 'cursor-gemini-3-pro' // Gemini 3 Pro
  | 'cursor-gemini-3-flash' // Gemini 3 Flash
  | 'cursor-gpt-5.2' // GPT-5.2 via Cursor
  | 'cursor-gpt-5.3-codex' // GPT-5.3 Codex via Cursor
  | 'cursor-grok-code'; // Grok Code

/**
 * Legacy Cursor model IDs (without prefix or from older versions) for migration support
 */
export type LegacyCursorModelId =
  | 'auto'
  | 'composer-1'
  | 'composer-1.5'
  | 'sonnet-4.5'
  | 'sonnet-4.5-thinking'
  | 'opus-4.5'
  | 'opus-4.5-thinking'
  | 'opus-4.6'
  | 'opus-4.6-thinking'
  | 'opus-4.1'
  | 'gemini-3-pro'
  | 'gemini-3-flash'
  | 'grok'
  | 'grok-code';

/**
 * Cursor model metadata
 */
export interface CursorModelConfig {
  id: CursorModelId;
  label: string;
  description: string;
  hasThinking: boolean;
  /** Whether the model supports vision/image inputs (currently not supported by Cursor CLI) */
  supportsVision: boolean;
}

/**
 * Complete model map for Cursor CLI
 * All keys use 'cursor-' prefix for consistent provider routing.
 * Updated to match https://cursor.com/docs/models (Feb 2026)
 */
export const CURSOR_MODEL_MAP: Record<CursorModelId, CursorModelConfig> = {
  'cursor-auto': {
    id: 'cursor-auto',
    label: 'Auto (Recommended)',
    description: 'Automatically selects the best model for each task',
    hasThinking: false,
    supportsVision: false, // Vision not yet supported by Cursor CLI
  },
  'cursor-composer-1.5': {
    id: 'cursor-composer-1.5',
    label: 'Composer 1.5',
    description: 'Cursor Composer 1.5 agent model optimized for multi-file edits',
    hasThinking: true,
    supportsVision: false,
  },
  'cursor-sonnet-4.5': {
    id: 'cursor-sonnet-4.5',
    label: 'Claude Sonnet 4.5',
    description: 'Anthropic Claude Sonnet 4.5 via Cursor',
    hasThinking: false,
    supportsVision: false, // Model supports vision but Cursor CLI doesn't pass images
  },
  'cursor-sonnet-4.5-thinking': {
    id: 'cursor-sonnet-4.5-thinking',
    label: 'Claude Sonnet 4.5 (Thinking)',
    description: 'Claude Sonnet 4.5 with extended thinking enabled',
    hasThinking: true,
    supportsVision: false,
  },
  'cursor-opus-4.6': {
    id: 'cursor-opus-4.6',
    label: 'Claude Opus 4.6',
    description: 'Anthropic Claude Opus 4.6 — most intelligent model for agents and coding',
    hasThinking: false,
    supportsVision: false,
  },
  'cursor-opus-4.6-thinking': {
    id: 'cursor-opus-4.6-thinking',
    label: 'Claude Opus 4.6 (Thinking)',
    description: 'Claude Opus 4.6 with extended thinking enabled',
    hasThinking: true,
    supportsVision: false,
  },
  'cursor-gemini-3-pro': {
    id: 'cursor-gemini-3-pro',
    label: 'Gemini 3 Pro',
    description: 'Google Gemini 3 Pro via Cursor',
    hasThinking: false,
    supportsVision: false,
  },
  'cursor-gemini-3-flash': {
    id: 'cursor-gemini-3-flash',
    label: 'Gemini 3 Flash',
    description: 'Google Gemini 3 Flash (faster)',
    hasThinking: false,
    supportsVision: false,
  },
  'cursor-gpt-5.2': {
    id: 'cursor-gpt-5.2',
    label: 'GPT-5.2',
    description: 'OpenAI GPT-5.2 via Cursor',
    hasThinking: false,
    supportsVision: false,
  },
  'cursor-gpt-5.3-codex': {
    id: 'cursor-gpt-5.3-codex',
    label: 'GPT-5.3 Codex',
    description: 'OpenAI GPT-5.3 Codex — optimized for code generation',
    hasThinking: false,
    supportsVision: false,
  },
  'cursor-grok-code': {
    id: 'cursor-grok-code',
    label: 'Grok Code',
    description: 'xAI Grok Code via Cursor',
    hasThinking: false,
    supportsVision: false,
  },
};

/**
 * Map from legacy model IDs to canonical prefixed IDs
 * Includes both bare IDs (without cursor- prefix) and
 * old canonical IDs that have been renamed/replaced.
 */
export const LEGACY_CURSOR_MODEL_MAP: Record<LegacyCursorModelId, CursorModelId> = {
  auto: 'cursor-auto',
  'composer-1': 'cursor-composer-1.5', // Composer 1 → 1.5
  'composer-1.5': 'cursor-composer-1.5',
  'sonnet-4.5': 'cursor-sonnet-4.5',
  'sonnet-4.5-thinking': 'cursor-sonnet-4.5-thinking',
  'opus-4.5': 'cursor-opus-4.6', // Opus 4.5 → 4.6
  'opus-4.5-thinking': 'cursor-opus-4.6-thinking', // Opus 4.5 thinking → 4.6 thinking
  'opus-4.6': 'cursor-opus-4.6',
  'opus-4.6-thinking': 'cursor-opus-4.6-thinking',
  'opus-4.1': 'cursor-opus-4.6', // Opus 4.1 → 4.6
  'gemini-3-pro': 'cursor-gemini-3-pro',
  'gemini-3-flash': 'cursor-gemini-3-flash',
  grok: 'cursor-grok-code', // Grok → Grok Code
  'grok-code': 'cursor-grok-code',
};

/**
 * Map from old canonical cursor model IDs to new ones
 * Used for migrating settings that stored the old cursor-prefixed IDs
 */
export const DEPRECATED_CURSOR_MODEL_MAP: Record<string, CursorModelId> = {
  // Renamed/replaced models
  'cursor-composer-1': 'cursor-composer-1.5',
  'cursor-opus-4.5': 'cursor-opus-4.6',
  'cursor-opus-4.5-thinking': 'cursor-opus-4.6-thinking',
  'cursor-opus-4.1': 'cursor-opus-4.6',
  'cursor-grok': 'cursor-grok-code',
  // Removed GPT variants → map to closest available
  'cursor-gpt-5.1': 'cursor-gpt-5.2',
  'cursor-gpt-5.1-high': 'cursor-gpt-5.2',
  'cursor-gpt-5.2-high': 'cursor-gpt-5.2',
  'cursor-gpt-5.1-codex': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.1-codex-high': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.1-codex-max': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.1-codex-max-high': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.2-codex': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.2-codex-high': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.2-codex-max': 'cursor-gpt-5.3-codex',
  'cursor-gpt-5.2-codex-max-high': 'cursor-gpt-5.3-codex',
};

/**
 * Helper: Check if model has thinking capability
 */
export function cursorModelHasThinking(modelId: CursorModelId): boolean {
  return CURSOR_MODEL_MAP[modelId]?.hasThinking ?? false;
}

/**
 * Helper: Get display name for model
 */
export function getCursorModelLabel(modelId: CursorModelId): string {
  return CURSOR_MODEL_MAP[modelId]?.label ?? modelId;
}

/**
 * Helper: Get all cursor model IDs
 */
export function getAllCursorModelIds(): CursorModelId[] {
  return Object.keys(CURSOR_MODEL_MAP) as CursorModelId[];
}

// ============================================================================
// Model Grouping System
// Groups related model variants (e.g., sonnet-4.5 + sonnet-4.5-thinking) for UI display
// ============================================================================

/**
 * Type of variant options available for grouped models
 */
export type VariantType = 'compute' | 'thinking' | 'capacity';

/**
 * A single variant option within a grouped model
 */
export interface ModelVariant {
  id: CursorModelId;
  label: string;
  description?: string;
  badge?: string;
}

/**
 * A grouped model that contains multiple variant options
 */
export interface GroupedModel {
  baseId: string;
  label: string;
  description: string;
  variantType: VariantType;
  variants: ModelVariant[];
}

/**
 * Configuration for grouping Cursor models with variants
 * All variant IDs use 'cursor-' prefix for consistent provider routing.
 */
export const CURSOR_MODEL_GROUPS: GroupedModel[] = [
  // Sonnet 4.5 group (thinking mode)
  {
    baseId: 'cursor-sonnet-4.5-group',
    label: 'Claude Sonnet 4.5',
    description: 'Anthropic Claude Sonnet 4.5 via Cursor',
    variantType: 'thinking',
    variants: [
      { id: 'cursor-sonnet-4.5', label: 'Standard', description: 'Fast responses' },
      {
        id: 'cursor-sonnet-4.5-thinking',
        label: 'Thinking',
        description: 'Extended reasoning',
        badge: 'Reasoning',
      },
    ],
  },
  // Opus 4.6 group (thinking mode)
  {
    baseId: 'cursor-opus-4.6-group',
    label: 'Claude Opus 4.6',
    description: 'Anthropic Claude Opus 4.6 — most intelligent model for agents and coding',
    variantType: 'thinking',
    variants: [
      { id: 'cursor-opus-4.6', label: 'Standard', description: 'Fast responses' },
      {
        id: 'cursor-opus-4.6-thinking',
        label: 'Thinking',
        description: 'Extended reasoning',
        badge: 'Reasoning',
      },
    ],
  },
];

/**
 * Cursor models that are not part of any group (standalone)
 * All IDs use 'cursor-' prefix for consistent provider routing.
 */
export const STANDALONE_CURSOR_MODELS: CursorModelId[] = [
  'cursor-auto',
  'cursor-composer-1.5',
  'cursor-gemini-3-pro',
  'cursor-gemini-3-flash',
  'cursor-gpt-5.2',
  'cursor-gpt-5.3-codex',
  'cursor-grok-code',
];

/**
 * Get the group that a model belongs to (if any)
 */
export function getModelGroup(modelId: CursorModelId): GroupedModel | undefined {
  return CURSOR_MODEL_GROUPS.find((group) => group.variants.some((v) => v.id === modelId));
}

/**
 * Check if any variant in a group is the currently selected model
 */
export function isGroupSelected(
  group: GroupedModel,
  currentModelId: CursorModelId | undefined
): boolean {
  if (!currentModelId) return false;
  return group.variants.some((v) => v.id === currentModelId);
}

/**
 * Get the currently selected variant within a group
 */
export function getSelectedVariant(
  group: GroupedModel,
  currentModelId: CursorModelId | undefined
): ModelVariant | undefined {
  if (!currentModelId) return undefined;
  return group.variants.find((v) => v.id === currentModelId);
}

/**
 * Check if a model ID belongs to a group
 */
export function isGroupedCursorModel(modelId: CursorModelId): boolean {
  return CURSOR_MODEL_GROUPS.some((group) => group.variants.some((v) => v.id === modelId));
}
