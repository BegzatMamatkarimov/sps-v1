import { useId, type ComponentProps, type ReactNode } from 'react'
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'

interface TextFieldProps extends ComponentProps<'input'> {
  label: string
  /** Error text shown below in danger style; also marks the input invalid. */
  error?: string
  hint?: string
  /** Adds the `*` mark to the label. */
  required?: boolean
  /** Element placed inside the input at the right (e.g. a show/hide button). */
  endAdornment?: ReactNode
}

/** Label above, hint or error below, 36px input (docs/design-system.md#components). */
export function TextField({
  label,
  error,
  hint,
  required,
  endAdornment,
  id,
  ...input
}: TextFieldProps) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={inputId}>
        {label}
        {required && (
          <span aria-hidden className="text-danger">
            {' '}
            *
          </span>
        )}
      </FieldLabel>
      <div className="relative">
        <Input
          id={inputId}
          aria-invalid={error ? true : undefined}
          aria-describedby={error || hint ? messageId : undefined}
          required={required}
          className={endAdornment ? 'pr-10' : undefined}
          {...input}
        />
        {endAdornment && (
          <div className="absolute inset-y-0 right-0 flex items-center">{endAdornment}</div>
        )}
      </div>
      {error ? (
        <FieldError id={messageId}>{error}</FieldError>
      ) : (
        hint && <FieldDescription id={messageId}>{hint}</FieldDescription>
      )}
    </Field>
  )
}
