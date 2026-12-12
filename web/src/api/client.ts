import type {
  DashboardSummary,
  LoginResponse,
  Order,
  OrderInput,
  OrderStatus,
  Product,
  ProductFamily,
  ProductInput,
  ProductList,
  User,
} from './types'

const TOKEN_KEY = 'acme-erp-token'
const SESSION_EVENT = 'acme-erp:session-expired'

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export function getToken(): string | null {
  return window.localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string | null) {
  if (token) {
    window.localStorage.setItem(TOKEN_KEY, token)
  } else {
    window.localStorage.removeItem(TOKEN_KEY)
  }
}

export function onSessionExpired(listener: () => void) {
  window.addEventListener(SESSION_EVENT, listener)
  return () => window.removeEventListener(SESSION_EVENT, listener)
}

interface RequestOptions extends RequestInit {
  skipAuth?: boolean
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { skipAuth = false, headers, ...init } = options
  const requestHeaders = new Headers(headers)
  const token = getToken()
  if (!skipAuth && token) {
    requestHeaders.set('Authorization', `Bearer ${token}`)
  }
  if (init.body !== undefined && !(init.body instanceof FormData)) {
    requestHeaders.set('Content-Type', 'application/json')
  }

  let response: Response
  try {
    response = await fetch(`/api${path}`, { ...init, headers: requestHeaders })
  } catch {
    throw new ApiError(0, 'Could not reach ACME-ERP. Check your connection and try again.')
  }

  if (response.status === 401 && !skipAuth && token) {
    setToken(null)
    window.dispatchEvent(new Event(SESSION_EVENT))
  }

  if (response.status === 204) {
    return undefined as T
  }

  const contentType = response.headers.get('content-type') ?? ''
  const payload = contentType.includes('application/json') ? await response.json() : null

  if (!response.ok) {
    const message =
      payload?.error?.message ?? `The request failed with status ${response.status}.`
    throw new ApiError(response.status, message)
  }

  return payload as T
}

function query(values: Record<string, string | number | undefined>) {
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(values)) {
    if (value !== undefined && value !== '') {
      params.set(key, String(value))
    }
  }
  const encoded = params.toString()
  return encoded ? `?${encoded}` : ''
}

export const api = {
  auth: {
    login(email: string, password: string) {
      return request<LoginResponse>('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ email, password }),
        skipAuth: true,
      })
    },
    me() {
      return request<User>('/auth/me')
    },
  },
  users: {
    list() {
      return request<{ items: User[] }>('/users')
    },
  },
  dashboard: {
    get() {
      return request<DashboardSummary>('/dashboard')
    },
  },
  products: {
    list(filters: {
      search?: string
      familyId?: string
      category?: string
      status?: string
      page?: number
      pageSize?: number
    }) {
      return request<ProductList>(`/products${query(filters)}`)
    },
    get(id: string) {
      return request<Product>(`/products/${id}`)
    },
    create(input: ProductInput) {
      return request<Product>('/products', { method: 'POST', body: JSON.stringify(input) })
    },
    update(id: string, input: ProductInput) {
      return request<Product>(`/products/${id}`, { method: 'PUT', body: JSON.stringify(input) })
    },
    remove(id: string) {
      return request<void>(`/products/${id}`, { method: 'DELETE' })
    },
  },
  families: {
    list() {
      return request<{ items: ProductFamily[] }>('/product-families')
    },
    create(input: { name: string; description: string }) {
      return request<ProductFamily>('/product-families', {
        method: 'POST',
        body: JSON.stringify(input),
      })
    },
    update(id: string, input: { name: string; description: string }) {
      return request<ProductFamily>(`/product-families/${id}`, {
        method: 'PUT',
        body: JSON.stringify(input),
      })
    },
    remove(id: string) {
      return request<void>(`/product-families/${id}`, { method: 'DELETE' })
    },
  },
  orders: {
    list() {
      return request<{ items: Order[] }>('/orders')
    },
    get(id: string) {
      return request<Order>(`/orders/${id}`)
    },
    create(input: OrderInput) {
      return request<Order>('/orders', { method: 'POST', body: JSON.stringify(input) })
    },
    setStatus(id: string, status: OrderStatus) {
      return request<Order>(`/orders/${id}/status`, {
        method: 'PATCH',
        body: JSON.stringify({ status }),
      })
    },
  },
}
