import type { RiskLevel } from './common'
import type { RiskMethod } from './student.types'

export interface RocPoint {
  fpr: number
  tpr: number
}

export interface ModelMetrics {
  n: number
  positives: number
  auc: number
  aucCi: { low: number; high: number }
  prAuc: number
  /** the rules have no probability, so no Brier score */
  brier?: number
  threshold: number
  precision: number
  recall: number
  f1: number
  confusion: { TP: number; FP: number; TN: number; FN: number }
  roc: RocPoint[]
}

export interface Coefficient {
  feature: string
  weight: number
}

/** GET /dean/risk-model: the trained model and how it compares to the rules on an independent cohort. */
export interface RiskModel {
  method: RiskMethod
  cutoffs: { medium: number; high: number }
  threshold: number
  cvAuc: number
  bias: number
  coefficients: Coefficient[]
  data: {
    source: string
    trainSeed: number
    testSeed: number
    trainN: number
    testN: number
    positiveRate: number
    cohort: string
  }
  metrics: { ml: ModelMetrics; rules: ModelMetrics }
}

export interface Disagreement {
  studentId: string
  fullName: string
  groupName: string
  rules: { level: RiskLevel; score: number }
  ml: { level: RiskLevel; probability: number }
}

/** GET /dean/risk-compare: rows are the rules' level, columns the model's, in `levels` order. */
export interface RiskCompare {
  levels: RiskLevel[]
  matrix: number[][]
  total: number
  agree: number
  disagreements: Disagreement[]
}
