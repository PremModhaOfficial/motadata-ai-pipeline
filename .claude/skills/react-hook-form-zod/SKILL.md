---
name: react-hook-form-zod
description: React Hook Form + Zod validation patterns for the Motadata frontend. Covers form setup with zodResolver, schema definitions from user story field specs, field-level and cross-field validation, error display with motadata-react-library components, multi-step forms, dynamic fields, server error mapping, and form submission with TanStack Query mutations. Use when generating form components or validation schemas.
---

# React Hook Form + Zod Patterns

Form management and validation for all user input across the Motadata frontend.

## When to Activate

- When creating form components in `src/frontend/features/<feature>/components/`
- When defining Zod validation schemas from user story field definitions
- When handling form submission with TanStack Query mutations
- When implementing multi-step forms or dynamic field arrays
- When mapping server validation errors to form fields
- Used by: form-generator, page-generator, component-generator

## Form File Structure

```text
src/frontend/features/<feature>/components/<FormName>/
  ├── <FormName>.tsx           # Form component
  ├── <FormName>.schema.ts     # Zod schema + TypeScript types
  ├── <FormName>.test.tsx      # Form tests
  └── index.ts                 # Re-exports
```

## Zod Schema Pattern

### From User Story Field Definitions

```typescript
// src/frontend/features/auth/components/EmailForm/EmailForm.schema.ts
import { z } from 'zod'

// Schema mirrors the user story field definitions exactly
const emailFormSchema = z.object({
  email: z
    .string()
    .min(1, { message: 'Email is required' })
    .email({ message: 'Enter a valid email address' })
    .max(254, { message: 'Email must be under 254 characters' })
    .transform((val) => val.trim().toLowerCase()),
})

type EmailFormValues = z.infer<typeof emailFormSchema>

export { emailFormSchema }
export type { EmailFormValues }
```

### Complex Schema with Cross-Field Validation

```typescript
// src/frontend/features/users/components/CreateUserForm/CreateUserForm.schema.ts
import { z } from 'zod'

const createUserSchema = z
  .object({
    name: z
      .string()
      .min(2, { message: 'Name must be at least 2 characters' })
      .max(100, { message: 'Name must be under 100 characters' })
      .regex(/^[a-zA-Z\s'-]+$/, { message: 'Name contains invalid characters' }),

    email: z
      .string()
      .min(1, { message: 'Email is required' })
      .email({ message: 'Enter a valid email address' }),

    role: z.enum(['admin', 'operator', 'viewer'], {
      errorMap: () => ({ message: 'Select a valid role' }),
    }),

    password: z
      .string()
      .min(8, { message: 'Password must be at least 8 characters' })
      .regex(/[A-Z]/, { message: 'Must contain an uppercase letter' })
      .regex(/[a-z]/, { message: 'Must contain a lowercase letter' })
      .regex(/[0-9]/, { message: 'Must contain a number' })
      .regex(/[^A-Za-z0-9]/, { message: 'Must contain a special character' }),

    confirmPassword: z.string(),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: 'Passwords do not match',
    path: ['confirmPassword'],
  })

type CreateUserValues = z.infer<typeof createUserSchema>

export { createUserSchema }
export type { CreateUserValues }
```

### Conditional Validation

```typescript
const settingsSchema = z.discriminatedUnion('notificationType', [
  z.object({
    notificationType: z.literal('email'),
    emailAddress: z.string().email(),
    webhookUrl: z.string().optional(),
  }),
  z.object({
    notificationType: z.literal('webhook'),
    emailAddress: z.string().optional(),
    webhookUrl: z.string().url({ message: 'Enter a valid URL' }),
  }),
])
```

## Form Component Pattern

### Basic Form

```typescript
// src/frontend/features/auth/components/EmailForm/EmailForm.tsx
import { forwardRef } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Input, Button } from 'motadata-react-library'
import { cn } from 'motadata-react-library'
import { emailFormSchema, type EmailFormValues } from './EmailForm.schema'

interface EmailFormProps extends React.ComponentPropsWithoutRef<'form'> {
  onSubmitEmail: (values: EmailFormValues) => void | Promise<void>
  isLoading?: boolean
  defaultValues?: Partial<EmailFormValues>
}

const EmailForm = forwardRef<HTMLFormElement, EmailFormProps>(
  ({ onSubmitEmail, isLoading = false, defaultValues, className, ...props }, ref) => {
    const {
      register,
      handleSubmit,
      formState: { errors },
    } = useForm<EmailFormValues>({
      resolver: zodResolver(emailFormSchema),
      defaultValues: {
        email: '',
        ...defaultValues,
      },
    })

    return (
      <form
        ref={ref}
        onSubmit={handleSubmit(onSubmitEmail)}
        className={cn('mdt-flex mdt-flex-col mdt-gap-4', className)}
        noValidate
        {...props}
      >
        <div>
          <Input
            {...register('email')}
            type="email"
            placeholder="Enter your email"
            aria-invalid={Boolean(errors.email)}
            aria-describedby={errors.email ? 'email-error' : undefined}
            disabled={isLoading}
          />
          {errors.email && (
            <p id="email-error" className="mdt-mt-1 mdt-text-sm mdt-text-destructive" role="alert">
              {errors.email.message}
            </p>
          )}
        </div>

        <Button type="submit" disabled={isLoading}>
          {isLoading ? 'Submitting...' : 'Continue'}
        </Button>
      </form>
    )
  }
)
EmailForm.displayName = 'EmailForm'

export { EmailForm }
export type { EmailFormProps }
```

## Error Display Pattern

### Field-Level Error

```typescript
// Reusable error message component
interface FieldErrorProps {
  id: string
  message?: string
}

function FieldError({ id, message }: FieldErrorProps) {
  if (!message) return null

  return (
    <p id={id} className="mdt-mt-1 mdt-text-sm mdt-text-destructive" role="alert">
      {message}
    </p>
  )
}

// Usage:
<Input
  {...register('email')}
  aria-invalid={Boolean(errors.email)}
  aria-describedby={errors.email ? 'email-error' : undefined}
/>
<FieldError id="email-error" message={errors.email?.message} />
```

### Server Error Mapping

```typescript
import { useForm, type UseFormSetError } from 'react-hook-form'

// Map server validation errors to form fields
function mapServerErrors<T extends Record<string, unknown>>(
  serverErrors: Record<string, string[]>,
  setError: UseFormSetError<T>
): void {
  for (const [field, messages] of Object.entries(serverErrors)) {
    if (messages.length > 0) {
      setError(field as keyof T & string, {
        type: 'server',
        message: messages[0],
      })
    }
  }
}

// Usage in form submission:
const onSubmit = async (values: CreateUserValues) => {
  try {
    await createUser.mutateAsync(values)
  } catch (error) {
    if (isApiError(error) && error.response?.data.error.details) {
      mapServerErrors(error.response.data.error.details, form.setError)
    } else {
      form.setError('root', {
        message: 'Something went wrong. Please try again.',
      })
    }
  }
}

// Display root error:
{errors.root && (
  <div className="mdt-rounded-md mdt-bg-destructive/10 mdt-p-3 mdt-text-sm mdt-text-destructive" role="alert">
    {errors.root.message}
  </div>
)}
```

## Form + TanStack Query Mutation

```typescript
function CreateUserPage() {
  const createUser = useCreateUser()
  const navigate = useNavigate()

  const form = useForm<CreateUserValues>({
    resolver: zodResolver(createUserSchema),
    defaultValues: { name: '', email: '', role: 'viewer', password: '', confirmPassword: '' },
  })

  const onSubmit = async (values: CreateUserValues) => {
    try {
      const user = await createUser.mutateAsync(values)
      navigate(`/users/${user.id}`)
    } catch (error) {
      if (isApiError(error) && error.response?.data.error.details) {
        mapServerErrors(error.response.data.error.details, form.setError)
      } else {
        form.setError('root', { message: 'Failed to create user' })
      }
    }
  }

  return (
    <form onSubmit={form.handleSubmit(onSubmit)} noValidate>
      {/* form fields */}
      <Button type="submit" disabled={createUser.isPending}>
        {createUser.isPending ? 'Creating...' : 'Create User'}
      </Button>
    </form>
  )
}
```

## Multi-Step Form Pattern

```typescript
import { useState } from 'react'
import { useForm, FormProvider } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'

// Step schemas (separate for per-step validation)
const step1Schema = z.object({
  name: z.string().min(2),
  email: z.string().email(),
})

const step2Schema = z.object({
  role: z.enum(['admin', 'operator', 'viewer']),
  department: z.string().min(1),
})

// Full schema (for final submit)
const fullSchema = step1Schema.merge(step2Schema)
type FullFormValues = z.infer<typeof fullSchema>

const stepSchemas = [step1Schema, step2Schema] as const

function MultiStepForm() {
  const [step, setStep] = useState(0)

  const form = useForm<FullFormValues>({
    resolver: zodResolver(fullSchema),
    mode: 'onTouched',
    defaultValues: { name: '', email: '', role: 'viewer', department: '' },
  })

  const validateStep = async (): Promise<boolean> => {
    const fields = Object.keys(stepSchemas[step]!.shape) as Array<keyof FullFormValues>
    return form.trigger(fields)
  }

  const handleNext = async () => {
    const isValid = await validateStep()
    if (isValid) setStep((prev) => prev + 1)
  }

  const handleBack = () => setStep((prev) => prev - 1)

  const onSubmit = async (values: FullFormValues) => {
    // Submit all step data
  }

  return (
    <FormProvider {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} noValidate>
        {step === 0 && <Step1Fields />}
        {step === 1 && <Step2Fields />}

        <div className="mdt-flex mdt-gap-2 mdt-mt-4">
          {step > 0 && (
            <Button type="button" variant="secondary" onClick={handleBack}>Back</Button>
          )}
          {step < stepSchemas.length - 1 ? (
            <Button type="button" onClick={handleNext}>Next</Button>
          ) : (
            <Button type="submit">Submit</Button>
          )}
        </div>
      </form>
    </FormProvider>
  )
}
```

## Dynamic Field Array

```typescript
import { useFieldArray, useFormContext } from 'react-hook-form'

function TagsField() {
  const { control, register, formState: { errors } } = useFormContext()
  const { fields, append, remove } = useFieldArray({ control, name: 'tags' })

  return (
    <div>
      {fields.map((field, index) => (
        <div key={field.id} className="mdt-flex mdt-gap-2 mdt-items-start">
          <Input
            {...register(`tags.${index}.value`)}
            aria-invalid={Boolean(errors.tags?.[index]?.value)}
          />
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => remove(index)}
            aria-label={`Remove tag ${index + 1}`}
          >
            Remove
          </Button>
        </div>
      ))}
      <Button type="button" variant="secondary" onClick={() => append({ value: '' })}>
        Add Tag
      </Button>
    </div>
  )
}
```

## Anti-Patterns

```typescript
// NEVER: Use controlled inputs without register()
<Input value={email} onChange={(e) => setEmail(e.target.value)} />
// BAD — bypasses RHF. Use register() or Controller

// NEVER: Skip noValidate on form element
<form onSubmit={handleSubmit(onSubmit)}>
// BAD — browser validation conflicts with Zod. Always add noValidate

// NEVER: Define schemas inline in components
const schema = z.object({ ... })  // BAD — extract to .schema.ts file

// NEVER: Use form.watch() for every field (causes re-renders)
const allValues = form.watch()  // BAD — watch only what you need
const email = form.watch('email')  // OK — watching one field

// NEVER: Skip aria-invalid and aria-describedby
<Input {...register('email')} />
// BAD — no accessibility. Always connect errors to inputs

// NEVER: Validate on every change for expensive validations
mode: 'onChange'  // BAD for password strength, debounce, etc.
mode: 'onTouched' // GOOD — validate on blur, then on change after first error
```

## Common Mistakes

1. **Defining Zod schemas inline in component files** — Schemas must live in separate `*.schema.ts` files. Inline schemas are not reusable, not testable, and bloat the component file. The schema is also the single source of truth for TypeScript types via `z.infer`.

2. **Using controlled inputs without `register()`** — Writing `<Input value={email} onChange={...} />` bypasses React Hook Form entirely. Always use `register()` or `Controller` for RHF-managed fields. Manual state management defeats the purpose of using RHF.

3. **Skipping `noValidate` on form elements** — Without `noValidate`, the browser's built-in HTML5 validation runs alongside Zod validation, creating conflicting error messages. Always add `noValidate` to `<form>` elements.

4. **Using `form.watch()` on all fields** — `form.watch()` without arguments subscribes to every field change, causing the entire form to re-render on every keystroke. Only watch specific fields you need: `form.watch('email')`.

5. **Forgetting `aria-invalid` and `aria-describedby` on error fields** — Without these ARIA attributes, screen readers cannot associate error messages with their input fields. This is a WCAG 2.1 AA accessibility BLOCKER.
