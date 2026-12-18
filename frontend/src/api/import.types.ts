/** Mirrors docs/api.md#dean (Excel import). */
export type ImportKind = 'students' | 'grades' | 'attendance'

export const IMPORT_KINDS: ImportKind[] = ['students', 'grades', 'attendance']

export interface ImportError {
  /** The Excel row (the header is row 1). */
  row: number
  column: string
  code: string
}

export interface ImportCredential {
  email: string
  fullName: string
  password: string
}

export interface ImportResult {
  dryRun: boolean
  rows: number
  created: number
  updated: number
  unchanged: number
  errors: ImportError[]
  credentials?: ImportCredential[]
}
