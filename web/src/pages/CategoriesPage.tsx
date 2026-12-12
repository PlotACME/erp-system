import { useCallback, useEffect, useState } from "react";
import * as api from "../lib/api";
import type { ProductCategory } from "../lib/types";
import { CategoryDialog } from "../components/CategoryDialog";
import { ConfirmDialog } from "../components/ConfirmDialog";

export function CategoriesPage() {
  const [categories, setCategories] = useState<ProductCategory[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ProductCategory | null>(null);

  const load = useCallback(async () => {
    try {
      setCategories(await api.listCategories());
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load categories.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleSave(data: Omit<ProductCategory, "id">) {
    if (editing) {
      await api.updateCategory(editing.id, data);
    } else {
      await api.createCategory(data);
    }
    setEditing(null);
    await load();
  }

  async function handleDelete(category: ProductCategory) {
    await api.deleteCategory(category.id);
    await load();
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Categories</h1>
          <p className="page-subtitle">Product categories aggregate the products they contain.</p>
        </div>
        <button
          className="btn btn--primary"
          onClick={() => {
            setEditing(null);
            setDialogOpen(true);
          }}
        >
          + New category
        </button>
      </div>

      {error && <div className="error-banner">{error}</div>}

      {loading ? (
        <div className="empty-state">Loading…</div>
      ) : categories.length === 0 ? (
        <div className="empty-state">No categories yet.</div>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Name</th>
                <th>Description</th>
                <th aria-label="Actions" />
              </tr>
            </thead>
            <tbody>
              {categories.map((c) => (
                <tr key={c.id}>
                  <td>
                    <strong>{c.name}</strong>
                  </td>
                  <td>{c.description || "—"}</td>
                  <td>
                    <div className="row-actions">
                      <button
                        className="btn"
                        onClick={() => {
                          setEditing(c);
                          setDialogOpen(true);
                        }}
                      >
                        Edit
                      </button>
                      <ConfirmDialog
                        trigger={<button className="btn">Delete</button>}
                        title="Delete category"
                        description={`Delete “${c.name}”? Products in it keep their category id.`}
                        onConfirm={() => void handleDelete(c)}
                      />
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <CategoryDialog
        category={editing}
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        onSave={handleSave}
      />
    </div>
  );
}
