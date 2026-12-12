import {
  Button,
  Callout,
  Dialog,
  Flex,
  Grid,
  Select,
  Text,
  TextArea,
  TextField,
} from '@radix-ui/themes'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/client'
import type { Product, ProductCategory, ProductFamily, ProductStatus } from '../api/types'

const categories: ProductCategory[] = [
  'Everyday Goods',
  'Explosives & Weapons',
  'Vehicles & Gadgets',
]

const emptyForm = {
  name: '',
  sku: '',
  description: '',
  category: 'Everyday Goods' as ProductCategory,
  familyId: '',
  price: '',
  currency: 'USD',
  stock: '0',
  status: 'active' as ProductStatus,
}

export function ProductDialog({
  open,
  onOpenChange,
  product,
  families,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  product: Product | null
  families: ProductFamily[]
  onSaved: (product: Product) => void
}) {
  const [form, setForm] = useState(emptyForm)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!open) return
    setError('')
    if (product) {
      setForm({
        name: product.name,
        sku: product.sku,
        description: product.description,
        category: product.category,
        familyId: product.familyId ?? '',
        price: (product.priceCents / 100).toFixed(2),
        currency: product.currency,
        stock: String(product.stock),
        status: product.status,
      })
    } else {
      setForm(emptyForm)
    }
  }, [open, product])

  function set<K extends keyof typeof form>(key: K, value: (typeof form)[K]) {
    setForm((current) => ({ ...current, [key]: value }))
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    const price = Number.parseFloat(form.price)
    if (!Number.isFinite(price) || price < 0) {
      setError('Enter a valid price.')
      return
    }
    const stock = Number.parseInt(form.stock, 10)
    if (!Number.isInteger(stock) || stock < 0) {
      setError('Enter a valid stock quantity.')
      return
    }
    setBusy(true)
    try {
      const input = {
        name: form.name,
        sku: form.sku,
        description: form.description,
        category: form.category,
        familyId: form.familyId,
        priceCents: Math.round(price * 100),
        currency: form.currency || 'USD',
        stock,
        status: form.status,
      }
      const saved = product
        ? await api.products.update(product.id, input)
        : await api.products.create(input)
      onSaved(saved)
      onOpenChange(false)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save the product.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Content maxWidth="620px" className="dialog-content">
        <Dialog.Title>{product ? 'Edit product' : 'Add product'}</Dialog.Title>
        <Dialog.Description size="2" color="gray">
          {product
            ? 'Update the product record used by the Products API.'
            : 'Create a product in the ACME-ERP catalogue.'}
        </Dialog.Description>

        <form onSubmit={handleSubmit}>
          <Flex direction="column" gap="3" mt="4">
            {error ? (
              <Callout.Root color="red" size="1">
                <Callout.Text>{error}</Callout.Text>
              </Callout.Root>
            ) : null}

            <Grid columns={{ initial: '1', sm: '2' }} gap="3">
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Product name
                </Text>
                <TextField.Root
                  value={form.name}
                  onChange={(event) => set('name', event.target.value)}
                  placeholder="e.g. Everyday Utility Kit"
                  required
                />
              </label>
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  SKU
                </Text>
                <TextField.Root
                  value={form.sku}
                  onChange={(event) => set('sku', event.target.value)}
                  placeholder="e.g. EG-1001"
                  required
                />
              </label>
            </Grid>

            <label className="field">
              <Text as="span" size="2" weight="medium">
                Description
              </Text>
              <TextArea
                value={form.description}
                onChange={(event) => set('description', event.target.value)}
                placeholder="What is this product?"
                rows={3}
              />
            </label>

            <Grid columns={{ initial: '1', sm: '2' }} gap="3">
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Category
                </Text>
                <Select.Root
                  value={form.category}
                  onValueChange={(value) => set('category', value as ProductCategory)}
                >
                  <Select.Trigger />
                  <Select.Content>
                    {categories.map((category) => (
                      <Select.Item key={category} value={category}>
                        {category}
                      </Select.Item>
                    ))}
                  </Select.Content>
                </Select.Root>
              </label>
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Product family
                </Text>
                <Select.Root
                  value={form.familyId || 'none'}
                  onValueChange={(value) => set('familyId', value === 'none' ? '' : value)}
                >
                  <Select.Trigger placeholder="No family" />
                  <Select.Content>
                    <Select.Item value="none">No family</Select.Item>
                    {families.map((family) => (
                      <Select.Item key={family.id} value={family.id}>
                        {family.name}
                      </Select.Item>
                    ))}
                  </Select.Content>
                </Select.Root>
              </label>
            </Grid>

            <Grid columns={{ initial: '1', sm: '3' }} gap="3">
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Price
                </Text>
                <TextField.Root
                  type="number"
                  min="0"
                  step="0.01"
                  value={form.price}
                  onChange={(event) => set('price', event.target.value)}
                  placeholder="0.00"
                  required
                />
              </label>
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Currency
                </Text>
                <TextField.Root
                  value={form.currency}
                  onChange={(event) => set('currency', event.target.value.toUpperCase())}
                  maxLength={3}
                  required
                />
              </label>
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Stock
                </Text>
                <TextField.Root
                  type="number"
                  min="0"
                  step="1"
                  value={form.stock}
                  onChange={(event) => set('stock', event.target.value)}
                  required
                />
              </label>
            </Grid>

            <label className="field">
              <Text as="span" size="2" weight="medium">
                Status
              </Text>
              <Select.Root
                value={form.status}
                onValueChange={(value) => set('status', value as ProductStatus)}
              >
                <Select.Trigger />
                <Select.Content>
                  <Select.Item value="active">Active</Select.Item>
                  <Select.Item value="archived">Archived</Select.Item>
                </Select.Content>
              </Select.Root>
            </label>
          </Flex>

          <Flex gap="3" mt="5" justify="end">
            <Dialog.Close>
              <Button variant="soft" color="gray" type="button" disabled={busy}>
                Cancel
              </Button>
            </Dialog.Close>
            <Button type="submit" loading={busy}>
              {product ? 'Save changes' : 'Create product'}
            </Button>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  )
}
