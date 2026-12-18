import { z } from 'zod'

// Messages are field error codes mapped to translated text by the form.
export const passwordSchema = z
  .object({
    currentPassword: z.string().min(1, 'required'),
    newPassword: z.string().min(1, 'required').min(8, 'too_short').max(200, 'too_long'),
    repeatPassword: z.string().min(1, 'required'),
  })
  .refine((v) => v.newPassword === v.repeatPassword, {
    path: ['repeatPassword'],
    message: 'mismatch',
  })

export type PasswordValues = z.infer<typeof passwordSchema>
