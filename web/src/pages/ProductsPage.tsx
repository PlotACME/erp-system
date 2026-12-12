import { useCallback, useEffect, useState } from "react";
import * as api from "../lib/api";
import type { Product, ProductCategory } from "../lib/types";
import { ProductDialog } from "../components/ProductDialog";
import { ConfirmDialog } from "../components/ConfirmDialog";

const fmtMoney = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });

export function ProductsPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<ProductCategory[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<Product | null>(null);

  const load = useCallback(async () => {
    try {
      const [ps, cs] = await Promise.all([api.listProducts(), api.listCategories()]);
      setProducts(ps);
      setCategories(cs);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load products.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleSave(data: Omit<Product, "id" | "category">) {
    if (editing) {
      await api.updateProduct(editing.id, data);
    } else {
      await api.createProduct(data);
    }
    setEditing(null);
    await load();
  }

  async function handleDelete(product: Product) {
    await api.deleteProduct(product.id);
    await load();
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Products</h1>
          <p className="page-subtitle">Manage the product catalogue.</p>
        </div>
        <button
          className="btn btn--primary"
          onClick={() => {
            setEditing(null);
            setDialogOpen(true);
          }}
        >
          + New product
        </button>
      </div>

      {error && <div className="error-banner">{error}</div>}

      {loading ? (
        <div className="empty-state">Loading…</div>
      ) : products.length === 0 ? (
        <div className="empty-state">No products yet. Create one to get started.</div>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Name</th>
                <th>SKU</th>
                <th>Category</th>
                <th>Price</th>
                <th>Stock</th>
                <th aria-label="Actions" />
              </tr>
            </thead>
            <tbody>
              {products.map((p) => (
                <tr key={p.id}>
                  <td>
                    <strong>{p.name}</strong>
                    {p.description && (
                      <div style={{ color: "var(--text-muted)" }}>{p.description}</div>
                    )}
                  </td>
                  <td>{p.sku || "—"}</td>
                  <td>
                    <span className="badge">{p.category ?? "—"}</span>
                  </td>
                  <td>{fmtMoney.format(p.price)}</td>
                  <td>{p.stock}</td>
                  <td>
                    <div className="row-actions">
                      <button
                        className="btn"
                        onClick={() => {
                          setEditing(p);
                          setDialogOpen(true);
                        }}
                      >
                        Edit
                      </button>
                      <ConfirmDialog
                        trigger={<button className="btn">Delete</button>}
                        title="Delete product"
                        description={`Delete “${p.name}”? This cannot be undone.`}
                        onConfirm={() => void handleDelete(p)}
                      />
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <ProductDialog
        categories={categories}
        product={editing}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        onSave={handleSave}
      />
    </div>
  );
}
