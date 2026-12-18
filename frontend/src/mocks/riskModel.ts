import type { ModelMetrics, RiskCompare, RiskModel } from '@/api/riskModel.types'

/** A smooth concave ROC curve for a given AUC-ish bend, good enough for drawing in mock mode. */
function roc(power: number): { fpr: number; tpr: number }[] {
  return Array.from({ length: 21 }, (_, i) => {
    const fpr = i / 20
    return { fpr, tpr: Math.round(fpr ** power * 1000) / 1000 }
  })
}

const ml: ModelMetrics = {
  n: 3000,
  positives: 1140,
  auc: 0.941,
  aucCi: { low: 0.934, high: 0.948 },
  prAuc: 0.918,
  brier: 0.086,
  threshold: 0.42,
  precision: 0.84,
  recall: 0.88,
  f1: 0.86,
  confusion: { TP: 1003, FP: 191, TN: 1669, FN: 137 },
  roc: roc(0.22),
}

const rules: ModelMetrics = {
  n: 3000,
  positives: 1140,
  auc: 0.791,
  aucCi: { low: 0.78, high: 0.803 },
  prAuc: 0.69,
  threshold: 2,
  precision: 0.71,
  recall: 0.64,
  f1: 0.67,
  confusion: { TP: 730, FP: 298, TN: 1562, FN: 410 },
  roc: roc(0.5),
}

export const riskModelFixture: RiskModel = {
  method: 'RULES',
  cutoffs: { medium: 0.35, high: 0.65 },
  threshold: 0.42,
  cvAuc: 0.939,
  bias: -0.55,
  coefficients: [
    { feature: 'cum_gpa', weight: -1.42 },
    { feature: 'attendance', weight: -0.96 },
    { feature: 'prior_debts', weight: 0.71 },
    { feature: 'rk1_mean', weight: -0.52 },
    { feature: 'gpa_change', weight: -0.3 },
    { feature: 'rk1_missing', weight: 0.18 },
    { feature: 'points', weight: -0.12 },
  ],
  data: {
    source: 'synthetic',
    trainSeed: 20260101,
    testSeed: 20260202,
    trainN: 6000,
    testN: 3000,
    positiveRate: 0.38,
    cohort: 'latent ability and engagement',
  },
  metrics: { ml, rules },
}

export const riskCompareFixture: RiskCompare = {
  levels: ['LOW', 'MEDIUM', 'HIGH'],
  matrix: [
    [28, 4, 0],
    [3, 9, 5],
    [0, 2, 9],
  ],
  total: 60,
  agree: 46,
  disagreements: [
    {
      studentId: 'st-1',
      fullName: 'Aigerim Sadykova',
      groupName: 'IS-23-1',
      rules: { level: 'LOW', score: 1 },
      ml: { level: 'MEDIUM', probability: 0.47 },
    },
    {
      studentId: 'st-2',
      fullName: 'Daniyar Omarov',
      groupName: 'IS-23-2',
      rules: { level: 'HIGH', score: 5 },
      ml: { level: 'MEDIUM', probability: 0.51 },
    },
  ],
}
