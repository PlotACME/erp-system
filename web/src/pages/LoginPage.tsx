import { LockClosedIcon, PersonIcon } from '@radix-ui/react-icons'
import {
  Box,
  Button,
  Callout,
  Card,
  Flex,
  Heading,
  Text,
  TextField,
} from '@radix-ui/themes'
import { useState, type FormEvent } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'

export function LoginPage() {
  const { user, signIn } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  if (user) {
    return <Navigate to="/" replace />
  }

  const from = (location.state as { from?: { pathname?: string } } | null)?.from?.pathname ?? '/'

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    setBusy(true)
    try {
      await signIn(email, password)
      navigate(from, { replace: true })
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not sign in.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="login-screen">
      <div className="login-intro">
        <div className="brand-mark brand-mark--large" aria-hidden="true">
          A
        </div>
        <Heading size="8" weight="medium" className="login-title">
          ACME-ERP
        </Heading>
        <Text as="p" size="3" color="gray" className="login-subtitle">
          Product management, orders and operations in one clear workspace.
        </Text>
      </div>

      <Card size="4" className="login-card">
        <form onSubmit={handleSubmit}>
          <Flex direction="column" gap="4">
            <Box>
              <Heading size="5" weight="medium">
                Sign in
              </Heading>
              <Text as="p" size="2" color="gray" mt="1">
                Use your ACME account to continue.
              </Text>
            </Box>

            {error ? (
              <Callout.Root color="red" size="1">
                <Callout.Text>{error}</Callout.Text>
              </Callout.Root>
            ) : null}

            <Box>
              <Text as="label" size="2" weight="medium" htmlFor="email">
                Email
              </Text>
              <TextField.Root
                id="email"
                type="email"
                autoComplete="username"
                placeholder="you@acme.test"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                required
                mt="1"
              >
                <TextField.Slot>
                  <PersonIcon />
                </TextField.Slot>
              </TextField.Root>
            </Box>

            <Box>
              <Text as="label" size="2" weight="medium" htmlFor="password">
                Password
              </Text>
              <TextField.Root
                id="password"
                type="password"
                autoComplete="current-password"
                placeholder="Your password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
                mt="1"
              >
                <TextField.Slot>
                  <LockClosedIcon />
                </TextField.Slot>
              </TextField.Root>
            </Box>

            <Button type="submit" size="3" loading={busy} className="login-button">
              Sign in
            </Button>
          </Flex>
        </form>
        <Text as="p" size="1" color="gray" align="center" mt="4">
          Demo workspace: admin@acme.test · acme-admin
        </Text>
      </Card>

      <Text as="p" size="1" color="gray" className="login-footer">
        ACME, Inc · Clear, minimalist tools for everyday work.
      </Text>
    </div>
  )
}
