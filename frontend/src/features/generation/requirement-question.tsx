import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import type { RefCallBack } from 'react-hook-form'
import { Checkbox } from '@/components/ui/checkbox'
import { FieldSet, FieldLegend } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Textarea } from '@/components/ui/textarea'
import type { RequirementQuestion as Question } from '@/shared/api/types'
import { answerLimit, type DraftAnswer } from './questionnaire-schema'

export function RequirementQuestion({
  question: q,
  answer,
  onChange,
  onBlur,
  inputRef,
  error,
  disabled,
}: {
  question: Question
  answer: DraftAnswer
  onChange: (answer: DraftAnswer) => void
  onBlur: () => void
  inputRef: RefCallBack
  error?: string | undefined
  disabled: boolean
}) {
  const { t } = useTranslation()
  const id = useId()
  const describedBy = error ? `${id}-error` : `${id}-hint`
  const shared = {
    'aria-labelledby': `${id}-label`,
    'aria-describedby': describedBy,
    'aria-invalid': Boolean(error),
    disabled,
    onBlur,
  }
  return (
    <FieldSet disabled={disabled} className="gap-3 border-t pt-5">
      <FieldLegend variant="label" id={`${id}-label`} className="mb-0">
        {q.question}{' '}
        <span className="text-muted-foreground">
          ({t(q.required ? 'requirements.required' : 'requirements.optional')})
        </span>
      </FieldLegend>
      <p id={`${id}-hint`} className="text-xs text-muted-foreground">
        {q.type === 'multi_choice'
          ? t('requirements.maxAnswers', { count: answerLimit(q) })
          : q.type === 'duration'
            ? t('requirements.minutesHint')
            : q.type === 'free_text'
              ? t('requirements.maxLength', { count: Math.min(q.maxLength || 2000, 2000) })
              : t('requirements.answerHint')}
      </p>
      {q.type === 'single_choice' || q.type === 'boolean' ? (
        <RadioGroup
          {...shared}
          ref={inputRef}
          value={q.type === 'boolean' ? answer.value : (answer.selectedValues[0] ?? '')}
          onValueChange={(value) =>
            onChange(
              q.type === 'boolean' ? { value, selectedValues: [] } : { value: '', selectedValues: [value] },
            )
          }
        >
          {(q.type === 'boolean'
            ? [
                { value: 'true', label: t('requirements.yes') },
                { value: 'false', label: t('requirements.no') },
              ]
            : q.options
          ).map((option, index) => (
            <label
              key={option.value}
              htmlFor={`${id}-${index}`}
              className="flex cursor-pointer items-center gap-3 rounded-md border p-3 text-sm has-[[data-state=checked]]:border-primary"
            >
              <RadioGroupItem id={`${id}-${index}`} value={option.value} disabled={disabled} />
              {option.label}
            </label>
          ))}
        </RadioGroup>
      ) : q.type === 'multi_choice' ? (
        <div role="group" {...shared} className="space-y-2">
          {q.options.map((option, index) => {
            const checked = answer.selectedValues.includes(option.value)
            return (
              <label
                key={option.value}
                htmlFor={`${id}-${index}`}
                className="flex cursor-pointer items-center gap-3 rounded-md border p-3 text-sm has-[[data-state=checked]]:border-primary"
              >
                <Checkbox
                  id={`${id}-${index}`}
                  ref={index === 0 ? inputRef : undefined}
                  checked={checked}
                  disabled={disabled || (!checked && answer.selectedValues.length >= answerLimit(q))}
                  onCheckedChange={(next) =>
                    onChange({
                      value: '',
                      selectedValues:
                        next === true
                          ? [...answer.selectedValues, option.value]
                          : answer.selectedValues.filter((value) => value !== option.value),
                    })
                  }
                />
                {option.label}
              </label>
            )
          })}
        </div>
      ) : q.type === 'free_text' ? (
        <Textarea
          {...shared}
          ref={inputRef}
          value={answer.value}
          maxLength={Math.min(q.maxLength || 2000, 2000)}
          onChange={(e) => onChange({ value: e.target.value, selectedValues: [] })}
          rows={3}
        />
      ) : (
        <Input
          {...shared}
          ref={inputRef}
          type="number"
          step="1"
          min={q.type === 'duration' ? 1 : undefined}
          value={answer.value}
          onChange={(e) => onChange({ value: e.target.value, selectedValues: [] })}
        />
      )}
      {error && (
        <p id={`${id}-error`} role="alert" className="text-sm text-destructive">
          {t(`requirements.validation.${error}`)}
        </p>
      )}
    </FieldSet>
  )
}
