export interface User {
  id: number;
  username: string;
  name: string;
  role: string;
}

export interface ProductCategory {
  id: number;
  name: string;
  description?: string;
}

export interface Product {
  id: number;
  name: string;
  sku: string;
  description?: string;
  price: number;
  stock: number;
  categoryId: number;
  category?: string;
}

export type Page = "products" | "categories" | "orders";
