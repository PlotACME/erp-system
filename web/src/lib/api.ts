import type { Product, ProductCategory, User } from "./types";

const TOKEN_KEY = "acme-erp-token";
const USER_KEY = "acme-erp-user";

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function getStoredUser(): User | null {
  const raw = localStorage.getItem(USER_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw) as User;
  } catch {
    return null;
  }
}

export function setSession(token: string, user: User): void {
  localStorage.setItem(TOKEN_KEY, token);
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearSession(): void {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Content-Type", "application/json");
  const token = getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const res = await fetch(path, { ...options, headers });
  if (res.status === 204) return undefined as T;

  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    const message =
      typeof body === "object" && body !== null && "error" in body
        ? String((body as { error: string }).error)
        : `Request failed (${res.status})`;
    throw new ApiError(res.status, message);
  }
  return body as T;
}

const json = (method: string, data?: unknown): RequestInit => ({
  method,
  body: data === undefined ? undefined : JSON.stringify(data),
});

// Authentication

export function login(username: string, password: string) {
  return request<{ token: string; user: User }>("/api/auth/login", json("POST", { username, password }));
}

export function register(username: string, password: string, name: string) {
  return request<User>("/api/auth/register", json("POST", { username, password, name }));
}

// Products API

export function listProducts() {
  return request<Product[]>("/api/products");
}

export function createProduct(data: Omit<Product, "id" | "category">) {
  return request<Product>("/api/products", json("POST", data));
}

export function updateProduct(id: number, data: Omit<Product, "id" | "category">) {
  return request<Product>(`/api/products/${id}`, json("PUT", data));
}

export function deleteProduct(id: number) {
  return request<void>(`/api/products/${id}`, { method: "DELETE" });
}

export function listCategories() {
  return request<ProductCategory[]>("/api/product-categories");
}

export function createCategory(data: Omit<ProductCategory, "id">) {
  return request<ProductCategory>("/api/product-categories", json("POST", data));
}

export function updateCategory(id: number, data: Omit<ProductCategory, "id">) {
  return request<ProductCategory>(`/api/product-categories/${id}`, json("PUT", data));
}

export function deleteCategory(id: number) {
  return request<void>(`/api/product-categories/${id}`, { method: "DELETE" });
}

// Orders API

export function listOrders() {
  return request<{ orders: unknown[]; total: number }>("/api/orders").then(
    (response) => response.orders,
  );
}
