import { Button, Card, Fieldset, Group, Progress, Radio, Stack, Text } from '@mantine/core'
import { useCounter, useDidUpdate } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useNavigate } from '@tanstack/react-router'
import { useRef } from 'react'
import type { SubmitEvent } from 'react'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { submitForm } from '../../forms/submitForm.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteSignupSurveySubmitMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  SignupCompanySize,
  SignupGoal,
  SignupRole,
  SignupSource,
} from '../../generated/site/types.gen.ts'
import { zSiteSignupSurveyInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { blankSurvey, OTHER, signupSurveySchema } from './signupSurveySchema.ts'
import type { Question } from './signupSurveySchema.ts'

interface Step {
  question: Question
  required: boolean
  title: string
  options: { value: string; label: string }[]
}

// The longest a question's "Other" text may be (the contract's limit).
function otherMaxLength(question: Question) {
  return zSiteSignupSurveyInput.shape[`${question}Other`].unwrap().maxLength ?? undefined
}

// The options of a question, one per value of its contract enum in the contract's order, each
// worded by labels: a value without its words fails to compile.
function choices<T extends string>(values: Record<string, T>, labels: Record<T, string>) {
  return Object.values(values).map((value) => ({ value, label: labels[value] }))
}

// The Sign-up survey: four screens, one question each, answers sent once after the last.
// Nothing is kept before that, so a closed tab starts the survey again at the next sign-in.
export function SignupSurveyPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const steps: Step[] = [
    {
      question: 'role',
      required: true,
      title: t(($) => $.signupSurvey.role.title),
      options: choices(SignupRole, {
        founder: t(($) => $.signupSurvey.role.founder),
        marketer: t(($) => $.signupSurvey.role.marketer),
        developer: t(($) => $.signupSurvey.role.developer),
        product: t(($) => $.signupSurvey.role.product),
        other: t(($) => $.signupSurvey.other),
      }),
    },
    {
      question: 'companySize',
      required: true,
      title: t(($) => $.signupSurvey.companySize.title),
      options: choices(SignupCompanySize, {
        '1': t(($) => $.signupSurvey.companySize.size1),
        '2_10': t(($) => $.signupSurvey.companySize.size2to10),
        '11_50': t(($) => $.signupSurvey.companySize.size11to50),
        '51_200': t(($) => $.signupSurvey.companySize.size51to200),
        '201_1000': t(($) => $.signupSurvey.companySize.size201to1000),
        '1000_plus': t(($) => $.signupSurvey.companySize.size1000plus),
        other: t(($) => $.signupSurvey.other),
      }),
    },
    {
      question: 'mainGoal',
      required: true,
      title: t(($) => $.signupSurvey.mainGoal.title),
      options: choices(SignupGoal, {
        broadcasts: t(($) => $.signupSurvey.mainGoal.broadcasts),
        automations: t(($) => $.signupSurvey.mainGoal.automations),
        tracking: t(($) => $.signupSurvey.mainGoal.tracking),
        contacts: t(($) => $.signupSurvey.mainGoal.contacts),
        exploring: t(($) => $.signupSurvey.mainGoal.exploring),
        other: t(($) => $.signupSurvey.other),
      }),
    },
    {
      question: 'heardFrom',
      required: false,
      title: t(($) => $.signupSurvey.heardFrom.title),
      options: choices(SignupSource, {
        search: t(($) => $.signupSurvey.heardFrom.search),
        github: t(($) => $.signupSurvey.heardFrom.github),
        social: t(($) => $.signupSurvey.heardFrom.social),
        recommendation: t(($) => $.signupSurvey.heardFrom.recommendation),
        other: t(($) => $.signupSurvey.other),
      }),
    },
  ]

  const submit = useResourceMutation({
    mutation: siteSignupSurveySubmitMutation(),
    // The route guards read the current user from the cache, which the QueryClient reads again
    // after the answer, accepted or refused, before the page leaves.
    errorTitle: t(($) => $.signupSurvey.errorTitle),
    // A 409 says the survey is not due (answered elsewhere, or the Instance stopped asking): go
    // where the guard sends them, with no error toast.
    handleError: async (error) => {
      if (!hasErrorStatus(error, [409])) {
        return false
      }
      await navigate({ to: indexRoute.to })
      return true
    },
    onDone: async () => {
      await navigate({ to: indexRoute.to })
    },
  })

  const form = useAppForm({
    defaultValues: blankSurvey,
    validators: { onDynamic: signupSurveySchema },
    // The values go as they are; the parse, which changes none, gives them the request's type
    // (a question is no longer null once the schema let the submit through).
    onSubmit: ({ value }) => submit.mutate({ body: signupSurveySchema.parse(value) }),
    // Next is the submit of its screen only (below), so the form's own revalidation on change
    // (useAppForm) has not started: a screen that showed an error clears it as it is corrected.
    listeners: {
      onChange: ({ fieldApi }) => {
        if (fieldApi.state.meta.errors.length > 0) {
          void fieldApi.validate('submit')
        }
      },
    },
  })

  const [index, { increment, decrement }] = useCounter(0, { min: 0, max: steps.length - 1 })
  const heading = useRef<HTMLHeadingElement>(null)
  useDidUpdate(() => heading.current?.focus(), [index])

  const step = steps[index]
  const choice = useSelector(form.store, (state) => (step ? state.values[step.question] : null))
  if (!step) {
    return null
  }
  const isLast = index === steps.length - 1
  const otherField = `${step.question}Other` as const

  // Next submits the screen: it checks the screen's fields, which shows their errors, before the
  // following screen shows; Finish checks them all and sends the answers. A field's errors are
  // read from its meta: the form's schema puts them there.
  const next = async (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault()
    const shown = choice === OTHER ? [step.question, otherField] : [step.question]
    await Promise.all(shown.map(async (name) => form.validateField(name, 'submit')))
    if (shown.every((name) => form.getFieldMeta(name)?.errors.length === 0)) {
      increment()
    }
  }
  const finish = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault()
    void submitForm(form)
  }

  return (
    <CenteredLayout maw={520}>
      <Card withBorder padding="xl">
        <form onSubmit={isLast ? finish : (event) => void next(event)}>
          {/* The answers being sent block the form, as SaveForm's do. */}
          <Fieldset variant="unstyled" disabled={submit.isPending}>
            <Stack gap="lg">
              <Stack gap="xs">
                <Group justify="space-between" gap="xs">
                  <Text size="sm" c="dimmed">
                    {t(($) => $.signupSurvey.progress, { current: index + 1, total: steps.length })}
                  </Text>
                  {!step.required && (
                    <Text size="sm" c="dimmed">
                      {t(($) => $.signupSurvey.optional)}
                    </Text>
                  )}
                </Group>
                <Progress size="xs" value={((index + 1) / steps.length) * 100} aria-hidden />
              </Stack>
              <form.AppField key={step.question} name={step.question}>
                {(field) => (
                  <field.RadioGroupField
                    label={
                      <PageHeader
                        title={step.title}
                        headingProps={{ ref: heading, tabIndex: -1 }}
                      />
                    }
                    disabled={submit.isPending}
                  >
                    <Stack gap="xs">
                      {step.options.map((option) => (
                        <Radio.Card key={option.value} value={option.value} p="sm">
                          <Group wrap="nowrap">
                            <Radio.Indicator />
                            <Text size="sm">{option.label}</Text>
                          </Group>
                        </Radio.Card>
                      ))}
                    </Stack>
                  </field.RadioGroupField>
                )}
              </form.AppField>
              {choice === OTHER && (
                <form.AppField key={otherField} name={otherField}>
                  {(field) => (
                    <field.TextField
                      label={t(($) => $.signupSurvey.otherLabel)}
                      maxLength={otherMaxLength(step.question)}
                    />
                  )}
                </form.AppField>
              )}
              <Group>
                {index > 0 && (
                  <Button variant="default" onClick={decrement}>
                    {t(($) => $.signupSurvey.back)}
                  </Button>
                )}
                <Button ml="auto" type="submit" loading={submit.isPending}>
                  {isLast ? t(($) => $.signupSurvey.finish) : t(($) => $.signupSurvey.next)}
                </Button>
              </Group>
            </Stack>
          </Fieldset>
        </form>
      </Card>
    </CenteredLayout>
  )
}
