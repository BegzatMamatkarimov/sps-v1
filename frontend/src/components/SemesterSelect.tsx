import { useTranslation } from 'react-i18next'
import type { Semester } from '@/api/student.types'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

interface Props {
  semesters: Semester[]
  value: string | undefined
  onChange: (id: string) => void
}

/** Semester picker of the pages that show one semester at a time (student, teacher and dean). */
export function SemesterSelect({ semesters, value, onChange }: Props) {
  const { t } = useTranslation('common')
  if (semesters.length === 0) return null
  return (
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger aria-label={t('semester.label')} className="w-56">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {semesters.map((s) => (
          <SelectItem key={s.id} value={s.id}>
            {s.isCurrent ? t('semester.current', { name: s.name }) : s.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
