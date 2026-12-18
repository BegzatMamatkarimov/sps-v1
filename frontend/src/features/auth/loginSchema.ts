import { z } from 'zod'

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

// Messages are field error codes of docs/api.md#conventions; the form maps them to translated text.
export const loginSchema = z.object({
  email: z.string().trim().min(1, 'required').regex(EMAIL, 'invalid'),
  password: z.string().min(1, 'required'),
})

export type LoginValues = z.infer<typeof loginSchema>
