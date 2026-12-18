import { describe, expect, it } from 'vitest'
import { groupReportUrl, portfolioUrl, transcriptUrl } from './reports'

describe('report urls', () => {
  it('leaves studentId out for a student and adds it for staff', () => {
    expect(transcriptUrl('pdf')).toBe('/api/v1/reports/transcript?format=pdf')
    expect(transcriptUrl('xlsx', 's1')).toBe('/api/v1/reports/transcript?format=xlsx&studentId=s1')
    expect(portfolioUrl('s1')).toBe('/api/v1/reports/portfolio?format=pdf&studentId=s1')
  })

  it('adds the semester to a group report only when chosen', () => {
    expect(groupReportUrl('g1', 'pdf')).toBe('/api/v1/reports/group/g1?format=pdf')
    expect(groupReportUrl('g1', 'xlsx', 'sem')).toBe(
      '/api/v1/reports/group/g1?format=xlsx&semesterId=sem',
    )
  })
})
