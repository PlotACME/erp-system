import { EyeOpenIcon, PlusIcon } from '@radix-ui/react-icons'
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
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import type { Order, Product } from '../api/types'
import { EmptyState } from '../components/EmptyState'
import { OrderDialog } from '../components/OrderDialog'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'
import { formatCurrency, formatDateTime, formatNumber } from '../utils/format'

export function OrdersPage() {
  const navigate = useNavigate()
  const [orders, setOrders] = useState<Order[]>([])
  const [products, setProducts] = useState<Product[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [orderResponse, productResponse] = await Promise.all([
        api.orders.list(),
        api.products.list({ status: 'active', pageSize: 100 }),
      ])
      setOrders(orderResponse.items)
      setProducts(productResponse.items)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load orders.')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  return (
    <div className="page">
      <PageHeader
        title="Orders"
        description="Customer orders captured through the Orders API."
        actions={
          <Button onClick={() => setDialogOpen(true)}>
            <PlusIcon /> Create order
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
        ) : orders.length === 0 ? (
          <EmptyState
            title="No orders yet"
            description="Create the first order from the active product catalogue."
            action={<Button onClick={() => setDialogOpen(true)}>Create order</Button>}
          />
        ) : (
          <div className="table-scroll">
            <Table.Root size="2" variant="ghost">
              <Table.Header>
                <Table.Row>
                  <Table.ColumnHeaderCell>Order</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Customer</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Items</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Status</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Total</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Placed</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Actions</Table.ColumnHeaderCell>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {orders.map((order) => (
                  <Table.Row key={order.id}>
                    <Table.Cell>
                      <Text size="2" weight="medium">
                        {order.orderNumber}
                      </Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text as="div" size="2">
                        {order.customerName}
                      </Text>
                      <Text as="div" size="1" color="gray">
                        {order.customerEmail}
                      </Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2">{formatNumber(order.items.length)}</Text>
                    </Table.Cell>
                    <Table.Cell>
                      <StatusBadge status={order.status} />
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Text size="2" weight="medium">
                        {formatCurrency(order.totalCents, order.currency)}
                      </Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2" color="gray">
                        {formatDateTime(order.createdAt)}
                      </Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <IconButton asChild variant="ghost" color="gray" aria-label="View order">
                        <Link to={`/orders/${order.id}`}>
                          <EyeOpenIcon />
                        </Link>
                      </IconButton>
                    </Table.Cell>
                  </Table.Row>
                ))}
              </Table.Body>
            </Table.Root>
          </div>
        )}
      </Card>

      <OrderDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        products={products}
        onSaved={(order) => {
          void load()
          navigate(`/orders/${order.id}`)
        }}
      />
    </div>
  )
}
