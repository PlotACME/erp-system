import { Pencil1Icon, PlusIcon, TrashIcon } from '@radix-ui/react-icons'
import {
  Button,
  Callout,
  Card,
  Flex,
  IconButton,
  Spinner,
  Table,
  Text,
} from '@radix-ui/themes'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { ProductFamily } from '../api/types'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { EmptyState } from '../components/EmptyState'
import { FamilyDialog } from '../components/FamilyDialog'
import { PageHeader } from '../components/PageHeader'
import { formatDate, formatNumber } from '../utils/format'

export function FamiliesPage() {
  const [families, setFamilies] = useState<ProductFamily[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<ProductFamily | null>(null)
  const [deleting, setDeleting] = useState<ProductFamily | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const response = await api.families.list()
      setFamilies(response.items)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load product families.')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  async function handleDelete() {
    if (!deleting) return
    setDeleteBusy(true)
    try {
      await api.families.remove(deleting.id)
      setDeleting(null)
      await load()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete the family.')
    } finally {
      setDeleteBusy(false)
    }
  }

  return (
    <div className="page">
      <PageHeader
        title="Product families"
        description="Group products into coherent families for the catalogue."
        actions={
          <Button
            onClick={() => {
              setEditing(null)
              setDialogOpen(true)
            }}
          >
            <PlusIcon /> Add family
          </Button>
        }
      />

      {error ? (
        <Callout.Root color="red" mb="4">
          <Callout.Text>{error}</Callout.Text>
        </Callout.Root>
      ) : null}

      <Card className="section-card">
        {loading ? (
          <Flex justify="center" py="8">
            <Spinner size="3" />
          </Flex>
        ) : families.length === 0 ? (
          <EmptyState
            title="No product families yet"
            description="Create a family to start grouping the catalogue."
            action={
              <Button
                onClick={() => {
                  setEditing(null)
                  setDialogOpen(true)
                }}
              >
                Add family
              </Button>
            }
          />
        ) : (
          <div className="table-scroll">
            <Table.Root size="2" variant="ghost">
              <Table.Header>
                <Table.Row>
                  <Table.ColumnHeaderCell>Family</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Description</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Products</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Updated</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Actions</Table.ColumnHeaderCell>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {families.map((family) => (
                  <Table.Row key={family.id}>
                    <Table.Cell>
                      <Text size="2" weight="medium">
                        {family.name}
                      </Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2" color="gray">
                        {family.description || '—'}
                      </Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Text size="2">{formatNumber(family.productCount)}</Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2" color="gray">
                        {formatDate(family.updatedAt)}
                      </Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Flex gap="1" justify="end">
                        <IconButton
                          variant="ghost"
                          color="gray"
                          aria-label={`Edit ${family.name}`}
                          onClick={() => {
                            setEditing(family)
                            setDialogOpen(true)
                          }}
                        >
                          <Pencil1Icon />
                        </IconButton>
                        <IconButton
                          variant="ghost"
                          color="red"
                          aria-label={`Delete ${family.name}`}
                          onClick={() => setDeleting(family)}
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
        )}
      </Card>

      <FamilyDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        family={editing}
        onSaved={() => void load()}
      />

      <ConfirmDialog
        open={deleting !== null}
        onOpenChange={(open) => {
          if (!open) setDeleting(null)
        }}
        title="Delete product family"
        description={`Delete ${deleting?.name ?? 'this family'}? Products in it stay in the catalogue without a family.`}
        actionLabel="Delete family"
        busy={deleteBusy}
        onConfirm={() => void handleDelete()}
      />
    </div>
  )
}
