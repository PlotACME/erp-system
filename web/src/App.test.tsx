import { Theme } from '@radix-ui/themes'
import { render, screen } from '@testing-library/react'
import { BrowserRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { AuthProvider } from './auth/AuthContext'

const user = {
  id: 'user-1',
  name: 'ACME Administrator',
  email: 'admin@acme.test',
  role: 'admin',
  createdAt: '2026-01-05T09:00:00Z',
}

const summary = {
  productCount: 6,
  familyCount: 3,
  orderCount: 3,
  pendingOrderCount: 1,
  revenueCents: 1480495,
  lowStockCount: 2,
  recentOrders: [],
  lowStockProducts: [],
  ordersByStatus: [],
}

function jsonResponse(data: unknown) {
  return new Response(JSON.stringify(data), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  })
}

function renderApp() {
  return render(
    <Theme accentColor="orange" grayColor="sand" appearance="light">
      <BrowserRouter>
        <AuthProvider>
          <App />
        </AuthProvider>
      </BrowserRouter>
    </Theme>,
  )
}

describe('ACME-ERP application', () => {
  beforeEach(() => {
    window.localStorage.clear()
    window.history.pushState({}, '', '/')
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('shows the authentication screen when there is no session', async () => {
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument()
    expect(screen.getByText(/Demo workspace/)).toBeInTheDocument()
  })

  it('renders the overview for an authenticated administrator', async () => {
    window.localStorage.setItem('acme-erp-token', 'test-token')
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        const path = String(input)
        if (path.endsWith('/api/auth/me')) return jsonResponse(user)
        if (path.endsWith('/api/dashboard')) return jsonResponse(summary)
        throw new Error(`Unexpected request: ${path}`)
      }),
    )

    renderApp()

    expect(await screen.findByRole('heading', { name: 'Overview' })).toBeInTheDocument()
    expect(screen.getAllByText('Product families')).toHaveLength(2)
    expect(screen.getByText('$14,804.95')).toBeInTheDocument()
  })
})
