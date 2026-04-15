import { useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuth } from '@/providers/auth-provider'
import { authApi } from '@/api'
import { isAxiosError } from 'axios'
import { LayoutDashboard, CheckCircle2, Users, Zap } from 'lucide-react'
import type { ApiError } from '@/types'

const registerSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  email: z.string().email('Invalid email address'),
  password: z
    .string()
    .min(8, 'Must be at least 8 characters')
    .regex(/\d/, 'Must contain at least one number')
    .regex(/[^a-zA-Z0-9]/, 'Must contain at least one special character'),
})

type RegisterForm = z.infer<typeof registerSchema>

export function RegisterPage() {
  const navigate = useNavigate()
  const { login } = useAuth()
  const [serverError, setServerError] = useState('')
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})

  const {
    register: reg,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<RegisterForm>({
    resolver: zodResolver(registerSchema),
  })

  const onSubmit = async (data: RegisterForm) => {
    setServerError('')
    setFieldErrors({})
    try {
      const res = await authApi.register(data)
      login(res.data.token, res.data.user)
      navigate('/')
    } catch (err) {
      if (isAxiosError<ApiError>(err) && err.response) {
        const apiErr = err.response.data
        if (apiErr.fields) {
          setFieldErrors(apiErr.fields)
        } else {
          setServerError(apiErr.error)
        }
      } else {
        setServerError('Something went wrong. Please try again.')
      }
    }
  }

  return (
    <div className="flex min-h-screen">
      {/* Left — Form */}
      <div className="flex w-full flex-col justify-center px-6 py-12 sm:px-12 lg:w-1/2 lg:px-20">
        <div className="mx-auto w-full max-w-sm">
          <div className="mb-8">
            <div className="mb-6 flex items-center gap-2.5">
              <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-primary text-primary-foreground">
                <LayoutDashboard className="h-5 w-5" />
              </div>
              <span className="text-xl font-bold tracking-tight">TaskFlow</span>
            </div>
            <h1 className="text-2xl font-bold tracking-tight">Create your account</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              Get started with TaskFlow in seconds
            </p>
          </div>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
            {serverError && (
              <div className="rounded-md bg-destructive/10 p-3 text-sm text-destructive">
                {serverError}
              </div>
            )}

            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input id="name" placeholder="Jane Doe" className="h-11" {...reg('name')} />
              {(errors.name || fieldErrors.name) && (
                <p className="text-sm text-destructive">{errors.name?.message || fieldErrors.name}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" placeholder="jane@example.com" className="h-11" {...reg('email')} />
              {(errors.email || fieldErrors.email) && (
                <p className="text-sm text-destructive">{errors.email?.message || fieldErrors.email}</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input id="password" type="password" placeholder="••••••••" className="h-11" {...reg('password')} />
              <p className="text-xs text-muted-foreground">Min 8 chars, one number, one special character</p>
              {(errors.password || fieldErrors.password) && (
                <p className="text-sm text-destructive">{errors.password?.message || fieldErrors.password}</p>
              )}
            </div>

            <Button type="submit" className="h-11 w-full text-base" disabled={isSubmitting}>
              {isSubmitting ? 'Creating account...' : 'Create account'}
            </Button>

            <p className="text-center text-sm text-muted-foreground">
              Already have an account?{' '}
              <Link to="/login" className="font-medium text-primary underline-offset-4 hover:underline">
                Sign in
              </Link>
            </p>
          </form>
        </div>
      </div>

      {/* Right — Branding */}
      <div className="hidden lg:flex lg:w-1/2 lg:flex-col lg:items-center lg:justify-center lg:bg-primary lg:p-12 lg:text-primary-foreground">
        <div className="max-w-md space-y-8">
          <div>
            <h2 className="text-3xl font-bold tracking-tight">
              Organize your work,<br />ship with confidence.
            </h2>
            <p className="mt-3 text-primary-foreground/80">
              TaskFlow helps teams plan, track, and deliver projects with a beautiful Kanban board and powerful collaboration tools.
            </p>
          </div>

          <div className="space-y-4">
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-foreground/20">
                <CheckCircle2 className="h-4 w-4" />
              </div>
              <div>
                <p className="font-semibold">Kanban boards</p>
                <p className="text-sm text-primary-foreground/70">Drag and drop tasks across status columns</p>
              </div>
            </div>
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-foreground/20">
                <Users className="h-4 w-4" />
              </div>
              <div>
                <p className="font-semibold">Team collaboration</p>
                <p className="text-sm text-primary-foreground/70">Assign tasks and track progress together</p>
              </div>
            </div>
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-primary-foreground/20">
                <Zap className="h-4 w-4" />
              </div>
              <div>
                <p className="font-semibold">Priority tracking</p>
                <p className="text-sm text-primary-foreground/70">Filter and organize by priority and status</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
