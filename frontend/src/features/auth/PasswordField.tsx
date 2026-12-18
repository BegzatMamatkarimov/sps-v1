import { EyeIcon, EyeOffIcon } from 'lucide-react'
import { useState, type ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import { TextField } from '@/components/TextField'
import { IconButton } from '@/components/IconButton'

type Props = Omit<ComponentProps<typeof TextField>, 'type' | 'endAdornment'>

/** Password input with a show/hide eye button. */
export function PasswordField(props: Props) {
  const { t } = useTranslation('auth')
  const [visible, setVisible] = useState(false)
  return (
    <TextField
      {...props}
      type={visible ? 'text' : 'password'}
      endAdornment={
        <IconButton
          type="button"
          label={visible ? t('hidePassword') : t('showPassword')}
          className="text-muted-foreground"
          aria-pressed={visible}
          onClick={() => setVisible((v) => !v)}
        >
          {visible ? <EyeOffIcon /> : <EyeIcon />}
        </IconButton>
      }
    />
  )
}
