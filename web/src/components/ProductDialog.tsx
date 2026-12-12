import { useEffect, useState } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import * as Label from "@radix-ui/react-label";
import type { Product, ProductCategory } from "../lib/types";

interface ProductDialogProps {
  categories: ProductCategory[];
  product: Product | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSave: (data: Omit<Product, "id" | "category">) => Promise<void>;
}

const empty = {
  name: "",
  sku: "",
  description: "",
  price: "0",
  stock: "0",
  categoryId: "",
};

export function ProductDialog({ categories, product, open, onOpenChange, onSave }: ProductDialogProps) {
  const [form, setForm] = useState(empty);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (open) {
      setError("");
      setForm(
        product
          ? {
              name: product.name,
              sku: product.sku,
              description: product.description ?? "",
              price: String(product.price),
              stock: String(product.stock),
              categoryId: String(product.categoryId),
            }
          : empty,
      );
    }
  }, [open, product]);

  function set<K extends keyof typeof empty>(key: K, value: string) {
    setForm((f) => ({ ...f, [key]: value }));
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!form.name.trim()) {
      setError("Name is required.");
      return;
    }
    const categoryId = Number(form.categoryId);
    if (!categoryId) {
      setError("Choose a category.");
      return;
    }
    setSaving(true);
    setError("");
    try {
      await onSave({
        name: form.name.trim(),
        sku: form.sku.trim(),
        description: form.description.trim(),
        price: Number(form.price),
        stock: Number(form.stock),
        categoryId,
      });
      onOpenChange(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save product.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="dialog-overlay" />
        <Dialog.Content className="dialog-content">
          <Dialog.Title className="dialog-title">
            {product ? "Edit product" : "New product"}
          </Dialog.Title>
          <Dialog.Description className="dialog-desc">
            {product ? "Update the product details." : "Add a product to the catalogue."}
          </Dialog.Description>
          <form onSubmit={submit}>
            {error && <div className="error-banner">{error}</div>}
            <div className="field">
              <Label.Root htmlFor="p-name">Name</Label.Root>
              <input
                id="p-name"
                className="input"
                value={form.name}
                onChange={(e) => set("name", e.target.value)}
                autoFocus
              />
            </div>
            <div className="form-grid">
              <div className="field">
                <Label.Root htmlFor="p-sku">SKU</Label.Root>
                <input
                  id="p-sku"
                  className="input"
                  value={form.sku}
                  onChange={(e) => set("sku", e.target.value)}
                />
              </div>
              <div className="field">
                <Label.Root htmlFor="p-category">Category</Label.Root>
                <select
                  id="p-category"
                  className="input"
                  value={form.categoryId}
                  onChange={(e) => set("categoryId", e.target.value)}
                >
                  <option value="">Select…</option>
                  {categories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <Label.Root htmlFor="p-price">Price</Label.Root>
                <input
                  id="p-price"
                  className="input"
                  type="number"
                  min="0"
                  step="0.01"
                  value={form.price}
                  onChange={(e) => set("price", e.target.value)}
                />
              </div>
              <div className="field">
                <Label.Root htmlFor="p-stock">Stock</Label.Root>
                <input
                  id="p-stock"
                  className="input"
                  type="number"
                  min="0"
                  step="1"
                  value={form.stock}
                  onChange={(e) => set("stock", e.target.value)}
                />
              </div>
            </div>
            <div className="field">
              <Label.Root htmlFor="p-desc">Description</Label.Root>
              <textarea
                id="p-desc"
                className="input"
                rows={2}
                value={form.description}
                onChange={(e) => set("description", e.target.value)}
              />
            </div>
            <div className="dialog-actions">
              <Dialog.Close asChild>
                <button type="button" className="btn">
                  Cancel
                </button>
              </Dialog.Close>
              <button type="submit" className="btn btn--primary" disabled={saving}>
                {saving ? "Saving…" : "Save"}
              </button>
            </div>
          </form>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
