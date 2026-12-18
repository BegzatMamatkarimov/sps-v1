export const IMPORT_STEPS = ['kind', 'upload', 'preview', 'result'] as const
export type ImportStep = (typeof IMPORT_STEPS)[number]
