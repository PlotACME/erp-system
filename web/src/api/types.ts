export type Role = 'admin' | 'staff'
export type ProductStatus = 'active' | 'archived'
export type OrderStatus = 'pending' | 'confirmed' | 'fulfilled' | 'cancelled'
export type ProductCategory = 'Everyday Goods' | 'Explosives & Weapons' | 'Vehicles & Gadgets'

export interface User {
  id: string
  email: string
  name: string
  role: Role
  createdAt: string
}

export interface ProductFamily {
  id: string
  name: string
  description: string
  productCount: number
  createdAt: string
  updatedAt: string
}

export interface Product {
  id: string
  name: string
  sku: string
  description: string
  category: ProductCategory
  familyId?: string
  familyName?: string
  priceCents: number
  currency: string
  stock: number
  status: ProductStatus
  createdAt: string
  updatedAt: string
}

export interface ProductInput {
  name: string
  sku: string
  description: string
  category: ProductCategory
  familyId: string
  priceCents: number
  currency: string
  stock: number
  status: ProductStatus
}

export interface ProductList {
  items: Product[]
  total: number
  page: number
  pageSize: number
}

export interface OrderItem {
  id: string
  productId: string
  productName: string
  sku: string
  unitPriceCents: number
  quantity: number
  subtotalCents: number
}

export interface Order {
  id: string
  orderNumber: string
  customerName: string
  customerEmail: string
  status: OrderStatus
  notes: string
  totalCents: number
  currency: string
  items: OrderItem[]
  createdAt: string
  updatedAt: string
}

export interface OrderInput {
  customerName: string
  customerEmail: string
  notes: string
  items: { productId: string; quantity: number }[]
}

export interface StatusStat {
  status: OrderStatus
  count: number
}

export interface DashboardSummary {
  productCount: number
  familyCount: number
  orderCount: number
  pendingOrderCount: number
  revenueCents: number
  lowStockCount: number
  recentOrders: Order[]
  lowStockProducts: Product[]
  ordersByStatus: StatusStat[]
}

export interface LoginResponse {
  token: string
  expiresAt: string
  user: User
}
