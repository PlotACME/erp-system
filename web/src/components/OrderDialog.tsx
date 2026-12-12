import { PlusIcon, TrashIcon } from '@radix-ui/react-icons'
import {
  Box,
  Button,
  Callout,
  Dialog,
  Flex,
  Grid,
  IconButton,
  Select,
  Separator,
  Text,
  TextArea,
  TextField,
} from '@radix-ui/themes'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/client'
import type { Order, Product } from '../api/types'
import { formatCurrency } from '../utils/format'

interface Line {
  key: string
  productId: string
  quantity: string
}

let lineSequence = 0

function newLine(): Line {
  lineSequence += 1
  return { key: `line-${lineSequence}`, productId: '', quantity: '1' }
}

export function OrderDialog({
  open,
  onOpenChange,
  products,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  products: Product[]
  onSaved: (order: Order) => void
}) {
  const [customerName, setCustomerName] = useState('')
  const [customerEmail, setCustomerEmail] = useState('')
  const [notes, setNotes] = useState('')
  const [lines, setLines] = useState<Line[]>([newLine()])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!open) return
    setCustomerName('')
    setCustomerEmail('')
    setNotes('')
    setLines([newLine()])
    setError('')
  }, [open])

  const total = lines.reduce((sum, line) => {
    const product = products.find((item) => item.id === line.productId)
    const quantity = Number.parseInt(line.quantity, 10)
    return sum + (product?.priceCents ?? 0) * (Number.isFinite(quantity) ? quantity : 0)
  }, 0)

  function updateLine(key: string, patch: Partial<Line>) {
    setLines((current) =>
      current.map((line) => (line.key === key ? { ...line, ...patch } : line)),
    )
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError('')
    const items = lines
      .filter((line) => line.productId)
      .map((line) => ({
        productId: line.productId,
        quantity: Number.parseInt(line.quantity, 10),
      }))
    if (items.length === 0) {
      setError('Add at least one product to the order.')
      return
    }
    if (items.some((item) => !Number.isInteger(item.quantity) || item.quantity < 1)) {
      setError('Every order item needs a quantity of at least 1.')
      return
    }
    setBusy(true)
    try {
      const saved = await api.orders.create({
        customerName,
        customerEmail,
        notes,
        items,
      })
      onSaved(saved)
      onOpenChange(false)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not create the order.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Content maxWidth="700px" className="dialog-content">
        <Dialog.Title>Create order</Dialog.Title>
        <Dialog.Description size="2" color="gray">
          Orders are placed through the Orders API and priced from the current catalogue.
        </Dialog.Description>

        <form onSubmit={handleSubmit}>
          <Flex direction="column" gap="4" mt="4">
            {error ? (
              <Callout.Root color="red" size="1">
                <Callout.Text>{error}</Callout.Text>
              </Callout.Root>
            ) : null}
            {products.length === 0 ? (
              <Callout.Root color="orange" size="1">
                <Callout.Text>Create a product before placing an order.</Callout.Text>
              </Callout.Root>
            ) : null}

            <Grid columns={{ initial: '1', sm: '2' }} gap="3">
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Customer name
                </Text>
                <TextField.Root
                  value={customerName}
                  onChange={(event) => setCustomerName(event.target.value)}
                  placeholder="e.g. Northwind Traders"
                  required
                />
              </label>
              <label className="field">
                <Text as="span" size="2" weight="medium">
                  Customer email
                </Text>
                <TextField.Root
                  type="email"
                  value={customerEmail}
                  onChange={(event) => setCustomerEmail(event.target.value)}
                  placeholder="orders@example.test"
                  required
                />
              </label>
            </Grid>

            <Box>
              <Flex justify="between" align="center" mb="2">
                <Text size="2" weight="medium">
                  Order items
                </Text>
                <Button
                  type="button"
                  size="1"
                  variant="soft"
                  onClick={() => setLines((current) => [...current, newLine()])}
                >
                  <PlusIcon /> Add item
                </Button>
              </Flex>
              <Flex direction="column" gap="2">
                {lines.map((line) => {
                  const product = products.find((item) => item.id === line.productId)
                  return (
                    <Flex key={line.key} gap="2" align="start">
                      <Box style={{ flex: 1 }}>
                        <Select.Root
                          value={line.productId || undefined}
                          onValueChange={(value) => updateLine(line.key, { productId: value })}
                        >
                          <Select.Trigger placeholder="Select a product" style={{ width: '100%' }} />
                          <Select.Content>
                            {products.map((item) => (
                              <Select.Item key={item.id} value={item.id}>
                                {item.name} · {formatCurrency(item.priceCents, item.currency)}
                              </Select.Item>
                            ))}
                          </Select.Content>
                        </Select.Root>
                        {product ? (
                          <Text as="div" size="1" color="gray" mt="1">
                            {product.sku} · {product.stock} in stock
                          </Text>
                        ) : null}
                      </Box>
                      <TextField.Root
                        type="number"
                        min="1"
                        step="1"
                        style={{ width: 88 }}
                        value={line.quantity}
                        onChange={(event) => updateLine(line.key, { quantity: event.target.value })}
                        aria-label="Quantity"
                      />
                      <IconButton
                        type="button"
                        variant="soft"
                        color="gray"
                        aria-label="Remove item"
                        disabled={lines.length === 1}
                        onClick={() =>
                          setLines((current) => current.filter((item) => item.key !== line.key))
                        }
                      >
                        <TrashIcon />
                      </IconButton>
                    </Flex>
                  )
                })}
              </Flex>
            </Box>

            <label className="field">
              <Text as="span" size="2" weight="medium">
                Notes
              </Text>
              <TextArea
                value={notes}
                onChange={(event) => setNotes(event.target.value)}
                placeholder="Delivery instructions or internal notes"
                rows={2}
              />
            </label>

            <Separator size="4" />
            <Flex justify="between" align="center">
              <Text size="2" color="gray">
                Order total
              </Text>
              <Text size="5" weight="medium">
                {formatCurrency(total)}
              </Text>
            </Flex>
          </Flex>

          <Flex gap="3" mt="5" justify="end">
            <Dialog.Close>
              <Button variant="soft" color="gray" type="button" disabled={busy}>
                Cancel
              </Button>
            </Dialog.Close>
            <Button type="submit" loading={busy} disabled={products.length === 0}>
              Create order
            </Button>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  )
}
