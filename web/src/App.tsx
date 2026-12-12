import { useState } from "react";
import { Layout } from "./components/Layout";
import { LoginPage } from "./pages/LoginPage";
import { ProductsPage } from "./pages/ProductsPage";
import { CategoriesPage } from "./pages/CategoriesPage";
import { OrdersPage } from "./pages/OrdersPage";
import { clearSession, getStoredUser, getToken, setSession } from "./lib/api";
import type { Page, User } from "./lib/types";

export default function App() {
  const [user, setUser] = useState<User | null>(() => (getToken() ? getStoredUser() : null));
  const [page, setPage] = useState<Page>("products");

  function handleAuthenticated(token: string, next: User) {
    setSession(token, next);
    setUser(next);
  }

  function handleLogout() {
    clearSession();
    setUser(null);
    setPage("products");
  }

  if (!user) {
    return <LoginPage onAuthenticated={handleAuthenticated} />;
  }

  return (
    <Layout user={user} active={page} onNavigate={setPage} onLogout={handleLogout}>
      {page === "products" && <ProductsPage />}
      {page === "categories" && <CategoriesPage />}
      {page === "orders" && <OrdersPage />}
    </Layout>
  );
}
