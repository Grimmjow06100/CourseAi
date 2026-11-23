import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'

export function RequirementsConfirmation({
  version,
  pending,
  onConfirm,
}: {
  version: number
  pending: boolean
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  return (
    <section className="space-y-3" aria-label={t('requirements.confirmTitle')}>
      <h2 className="text-lg font-semibold">{t('requirements.confirmTitle')}</h2>
      <p className="text-sm text-muted-foreground">{t('requirements.confirmNote', { version })}</p>
      <Button variant="brand" disabled={pending} onClick={onConfirm}>
        {t(pending ? 'requirements.confirming' : 'requirements.confirm')}
      </Button>
    </section>
  )
}
