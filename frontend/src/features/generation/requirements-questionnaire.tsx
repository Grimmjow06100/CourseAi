import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import type { Questionnaire, RequirementsAnswers } from '@/shared/api/types'
import {
  applicableQuestions,
  questionnaireSchema,
  serializeAnswers,
  type QuestionnaireValues,
} from './questionnaire-schema'
import { RequirementQuestion } from './requirement-question'

export function RequirementsQuestionnaire({
  questionnaire,
  version,
  pending,
  onSubmit,
}: {
  questionnaire: Questionnaire
  version: number
  pending: boolean
  onSubmit: (body: RequirementsAnswers) => Promise<unknown>
}) {
  const { t } = useTranslation()
  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<QuestionnaireValues>({
    resolver: zodResolver(questionnaireSchema(questionnaire.questions)),
    defaultValues: { answers: questionnaire.questions.map(() => ({ value: '', selectedValues: [] })) },
  })
  const answers = useWatch({ control, name: 'answers' })
  const applicable = applicableQuestions(questionnaire.questions, answers)
  return (
    <form
      noValidate
      aria-busy={pending}
      className="space-y-5"
      onSubmit={(event) =>
        void handleSubmit(async (values) => {
          try {
            await onSubmit({
              roundId: questionnaire.roundId,
              requirementsVersion: version,
              answers: serializeAnswers(questionnaire.questions, values),
            })
          } catch {
            /* The parent keeps the API error visible across version changes. */
          }
        })(event)
      }
    >
      <div>
        <h2 className="text-lg font-semibold">{t('requirements.questions')}</h2>
        <p className="text-sm text-muted-foreground">
          {t('requirements.round', { round: questionnaire.sequence })}
        </p>
      </div>
      {questionnaire.questions.map(
        (question, index) =>
          applicable[index] && (
            <Controller
              key={question.id}
              control={control}
              name={`answers.${index}`}
              render={({ field }) => (
                <RequirementQuestion
                  question={question}
                  answer={field.value}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                  inputRef={field.ref}
                  error={errors.answers?.[index]?.value?.message}
                  disabled={pending}
                />
              )}
            />
          ),
      )}
      {errors.root && (
        <p role="alert" className="text-sm text-destructive">
          {t('requirements.validation.atLeastOne')}
        </p>
      )}
      <p className="text-xs text-muted-foreground">{t('requirements.answersNote')}</p>
      <Button variant="brand" type="submit" disabled={pending}>
        {t(pending ? 'requirements.sending' : 'requirements.sendAnswers')}
      </Button>
    </form>
  )
}
