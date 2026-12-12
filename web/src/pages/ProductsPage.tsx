import {
  MagnifyingGlassIcon,
  Pencil1Icon,
  PlusIcon,
  TrashIcon,
} from '@radix-ui/react-icons'
import {
  Button,
  Callout,
  Card,
  Flex,
  IconButton,
  Select,
  Spinner,
  Table,
  Text,
  TextField,
} from '@radix-ui/themes'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../api/client'
import type { Product, ProductCategory, ProductFamily, ProductList } from '../api/types'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { ProductDialog } from '../components/ProductDialog'
import { StatusBadge } from '../components/StatusBadge'
import { formatCurrency, formatNumber, titleCase } from '../utils/format'

const categories: ProductCategory[] = [
  'Everyday Goods',
  'Explosives & Weapons',
  'Vehicles & Gadgets',
]

export function ProductsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [result, setResult] = useState<ProductList | null>(null)
  const [families, setFamilies] = useState<ProductFamily[]>([])
  const [search, setSearch] = useState('')
  const [category, setCategory] = useState('')
  const [status, setStatus] = useState('')
  const [familyId, setFamilyId] = useState('')
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [deleting, setDeleting] = useState<Product | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)

  const loadProducts = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      setResult(
        await api.products.list({
          search,
          category,
          status,
          familyId,
          page,
          pageSize: 20,
        }),
      )
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load products.')
    } finally {
      setLoading(false)
    }
  }, [search, category, status, familyId, page])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadProducts()
    }, 200)
    return () => window.clearTimeout(timer)
  }, [loadProducts])

  useEffect(() => {
    api.families
      .list()
      .then((response) => setFamilies(response.items))
      .catch(() => setFamilies([]))
  }, [])

  useEffect(() => {
    if (searchParams.get('new') !== '1') return
    setEditing(null)
    setDialogOpen(true)
    const next = new URLSearchParams(searchParams)
    next.delete('new')
    setSearchParams(next, { replace: true })
  }, [searchParams, setSearchParams])

  function openCreate() {
    setEditing(null)
    setDialogOpen(true)
  }

  function openEdit(product: Product) {
    setEditing(product)
    setDialogOpen(true)
  }

  async function handleDelete() {
    if (!deleting) return
    setDeleteBusy(true)
    try {
      await api.products.remove(deleting.id)
      setDeleting(null)
      await loadProducts()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete the product.')
    } finally {
      setDeleteBusy(false)
    }
  }

  const totalPages = result ? Math.max(1, Math.ceil(result.total / result.pageSize)) : 1

  return (
    <div className="page">
      <PageHeader
        title="Products"
        description="Manage the catalogue served by the Products API."
        actions={
          <Button onClick={openCreate}>
            <PlusIcon /> Add product
          </Button>
        }
      />

      {error ? (
        <Callout.Root color="red" mb="4">
          <Callout.Text>{error}</Callout.Text>
        </Callout.Root>
      ) : null}

      <Card className="section-card">
        <Flex gap="2" wrap="wrap" mb="4" align="center">
          <TextField.Root
            className="filter-search"
            placeholder="Search name, SKU or description"
            value={search}
            onChange={(event) => {
              setSearch(event.target.value)
              setPage(1)
            }}
          >
            <TextField.Slot>
              <MagnifyingGlassIcon />
            </TextField.Slot>
          </TextField.Root>

          <Select.Root
            value={category || 'all'}
            onValueChange={(value) => {
              setCategory(value === 'all' ? '' : value)
              setPage(1)
            }}
          >
            <Select.Trigger />
            <Select.Content>
              <Select.Item value="all">All categories</Select.Item>
              {categories.map((item) => (
                <Select.Item key={item} value={item}>
                  {item}
                </Select.Item>
              ))}
            </Select.Content>
          </Select.Root>

          <Select.Root
            value={familyId || 'all'}
            onValueChange={(value) => {
              setFamilyId(value === 'all' ? '' : value)
              setPage(1)
            }}
          >
            <Select.Trigger />
            <Select.Content>
              <Select.Item value="all">All families</Select.Item>
              {families.map((family) => (
                <Select.Item key={family.id} value={family.id}>
                  {family.name}
                </Select.Item>
              ))}
            </Select.Content>
          </Select.Root>

          <Select.Root
            value={status || 'all'}
            onValueChange={(value) => {
              setStatus(value === 'all' ? '' : value)
              setPage(1)
            }}
          >
            <Select.Trigger />
            <Select.Content>
              <Select.Item value="all">All statuses</Select.Item>
              <Select.Item value="active">Active</Select.Item>
              <Select.Item value="archived">Archived</Select.Item>
            </Select.Content>
          </Select.Root>
        </Flex>

        {loading && !result ? (
          <Flex justify="center" py="8">
            <Spinner size="3" />
          </Flex>
        ) : result && result.items.length === 0 ? (
          <EmptyState
            title="No products found"
            description="Adjust the filters or add a product to the catalogue."
            action={<Button onClick={openCreate}>Add product</Button>}
          />
        ) : result ? (
          <>
            <div className="table-scroll">
              <Table.Root size="2" variant="ghost">
                <Table.Header>
                  <Table.Row>
                    <Table.ColumnHeaderCell>Product</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell>Category</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell>Family</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell align="right">Price</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell align="right">Stock</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell>Status</Table.ColumnHeaderCell>
                    <Table.ColumnHeaderCell align="right">Actions</Table.ColumnHeaderCell>
                  </Table.Row>
                </Table.Header>
                <Table.Body>
                  {result.items.map((product) => (
                    <Table.Row key={product.id}>
                      <Table.Cell>
                        <Text as="div" size="2" weight="medium">
                          {product.name}
                        </Text>
                        <Text as="div" size="1" color="gray">
                          {product.sku}
                        </Text>
                      </Table.Cell>
                      <Table.Cell>
                        <Text size="2">{product.category}</Text>
                      </Table.Cell>
                      <Table.Cell>
                        <Text size="2" color="gray">
                          {product.familyName || '—'}
                        </Text>
                      </Table.Cell>
                      <Table.Cell align="right">
                        <Text size="2">
                          {formatCurrency(product.priceCents, product.currency)}
                        </Text>
                      </Table.Cell>
                      <Table.Cell align="right">
                        <Text size="2" weight={product.stock <= 20 ? 'medium' : 'regular'}>
                          {formatNumber(product.stock)}
                        </Text>
                      </Table.Cell>
                      <Table.Cell>
                        <StatusBadge status={product.status} />
                      </Table.Cell>
                      <Table.Cell align="right">
                        <Flex gap="1" justify="end">
                          <IconButton
                            variant="ghost"
                            color="gray"
                            aria-label={`Edit ${product.name}`}
                            onClick={() => openEdit(product)}
                          >
                            <Pencil1Icon />
                          </IconButton>
                          <IconButton
                            variant="ghost"
                            color="red"
                            aria-label={`Delete ${product.name}`}
                            onClick={() => setDeleting(product)}
                          >
                            <TrashIcon />
                          </IconButton>
                        </Flex>
                      </Table.Cell>
                    </Table.Row>
                  ))}
                </Table.Body>
              </Table.Root>
            </div>

            <Flex justify="between" align="center" mt="4">
              <Text size="1" color="gray">
                {formatNumber(result.total)} products · page {result.page} of {totalPages}
              </Text>
              <Flex gap="2">
                <Button
                  variant="soft"
                  color="gray"
                  size="1"
                  disabled={page <= 1 || loading}
                  onClick={() => setPage((current) => Math.max(1, current - 1))}
                >
                  Previous
                </Button>
                <Button
                  variant="soft"
                  color="gray"
                  size="1"
                  disabled={page >= totalPages || loading}
                  onClick={() => setPage((current) => current + 1)}
                >
                  Next
                </Button>
              </Flex>
            </Flex>
          </>
        ) : null}
      </Card>

      <ProductDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        product={editing}
        families={families}
        onSaved={() => {
          if (!editing) setPage(1)
          void loadProducts()
        }}
      />

      <ConfirmDialog
        open={deleting !== null}
        onOpenChange={(open) => {
          if (!open) setDeleting(null)
        }}
        title="Delete product"
        description={`Delete ${deleting?.name ?? 'this product'}? Existing order history keeps its own product snapshot.`}
        actionLabel="Delete product"
        busy={deleteBusy}
        onConfirm={() => void handleDelete()}
      />

      <Text as="p" size="1" color="gray" className="page-footnote">
        Categories mirror the ACME product specialisations: {categories.map(titleCase).join(', ')}.
      </Text>
    </div>
  )
}
