import { ArrowLeftIcon, CheckIcon } from '@radix-ui/react-icons'
import {
  Box,
  Button,
  Callout,
  Card,
  Flex,
  Grid,
  Heading,
  Select,
  Separator,
  Spinner,
  Table,
  Text,
} from '@radix-ui/themes'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api } from '../api/client'
import type { Order, OrderStatus } from '../api/types'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'
import { formatCurrency, formatDateTime, formatNumber, titleCase } from '../utils/format'

const statuses: OrderStatus[] = ['pending', 'confirmed', 'fulfilled', 'cancelled']

export function OrderDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [order, setOrder] = useState<Order | null>(null)
  const [status, setStatus] = useState<OrderStatus>('pending')
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!id) return
    let active = true
    setLoading(true)
    api.orders
      .get(id)
      .then((response) => {
        if (!active) return
        setOrder(response)
        setStatus(response.status)
      })
      .catch((caught) => {
        if (active) {
          setError(caught instanceof Error ? caught.message : 'Could not load the order.')
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [id])

  async function saveStatus() {
    if (!order) return
    setBusy(true)
    setError('')
    try {
      const updated = await api.orders.setStatus(order.id, status)
      setOrder(updated)
      setStatus(updated.status)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update the order.')
    } finally {
      setBusy(false)
    }
  }

  if (loading) {
    return (
      <div className="page">
        <Flex justify="center" py="8">
          <Spinner size="3" />
        </Flex>
      </div>
    )
  }

  if (!order) {
    return (
      <div className="page">
        <Callout.Root color="red" mb="4">
          <Callout.Text>{error || 'Order not found.'}</Callout.Text>
        </Callout.Root>
        <Button variant="soft" onClick={() => navigate('/orders')}>
          <ArrowLeftIcon /> Back to orders
        </Button>
      </div>
    )
  }

  return (
    <div className="page">
      <Button variant="ghost" color="gray" size="1" onClick={() => navigate('/orders')}>
        <ArrowLeftIcon /> Back to orders
      </Button>
      <PageHeader
        title={order.orderNumber}
        description={`Placed by ${order.customerName} on ${formatDateTime(order.createdAt)}.`}
        actions={
          <Flex gap="2" align="center">
            <Select.Root value={status} onValueChange={(value) => setStatus(value as OrderStatus)}>
              <Select.Trigger />
              <Select.Content>
                {statuses.map((item) => (
                  <Select.Item key={item} value={item}>
                    {titleCase(item)}
                  </Select.Item>
                ))}
              </Select.Content>
            </Select.Root>
            <Button onClick={() => void saveStatus()} loading={busy} disabled={status === order.status}>
              <CheckIcon /> Save status
            </Button>
          </Flex>
        }
      />

      {error ? (
        <Callout.Root color="red" mb="4">
          <Callout.Text>{error}</Callout.Text>
        </Callout.Root>
      ) : null}

      <Grid columns={{ initial: '1', lg: '3' }} gap="4">
        <Card className="section-card order-items-card">
          <Flex justify="between" align="center" mb="3">
            <Heading size="4" weight="medium">
              Order items
            </Heading>
            <StatusBadge status={order.status} />
          </Flex>
          <div className="table-scroll">
            <Table.Root size="2" variant="ghost">
              <Table.Header>
                <Table.Row>
                  <Table.ColumnHeaderCell>Product</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Unit price</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Quantity</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell align="right">Subtotal</Table.ColumnHeaderCell>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {order.items.map((item) => (
                  <Table.Row key={item.id}>
                    <Table.Cell>
                      <Text as="div" size="2" weight="medium">
                        {item.productName}
                      </Text>
                      <Text as="div" size="1" color="gray">
                        {item.sku}
                      </Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Text size="2">
                        {formatCurrency(item.unitPriceCents, order.currency)}
                      </Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Text size="2">{formatNumber(item.quantity)}</Text>
                    </Table.Cell>
                    <Table.Cell align="right">
                      <Text size="2" weight="medium">
                        {formatCurrency(item.subtotalCents, order.currency)}
                      </Text>
                    </Table.Cell>
                  </Table.Row>
                ))}
              </Table.Body>
            </Table.Root>
          </div>
          <Separator size="4" my="4" />
          <Flex justify="end" align="center" gap="4">
            <Text size="2" color="gray">
              Order total
            </Text>
            <Heading size="5" weight="medium">
              {formatCurrency(order.totalCents, order.currency)}
            </Heading>
          </Flex>
        </Card>

        <Flex direction="column" gap="4">
          <Card className="section-card">
            <Heading size="3" weight="medium" mb="2">
              Customer
            </Heading>
            <Text as="div" size="2" weight="medium">
              {order.customerName}
            </Text>
            <Text as="div" size="2" color="gray">
              {order.customerEmail}
            </Text>
            {order.notes ? (
              <Box mt="3">
                <Text as="p" size="1" color="gray" weight="medium">
                  Notes
                </Text>
                <Text as="p" size="2" mt="1">
                  {order.notes}
                </Text>
              </Box>
            ) : null}
          </Card>
          <Card className="section-card">
            <Heading size="3" weight="medium" mb="2">
              Record
            </Heading>
            <Flex direction="column" gap="2">
              <Flex justify="between">
                <Text size="1" color="gray">
                  Order number
                </Text>
                <Text size="1">{order.orderNumber}</Text>
              </Flex>
              <Flex justify="between">
                <Text size="1" color="gray">
                  Items
                </Text>
                <Text size="1">{formatNumber(order.items.length)}</Text>
              </Flex>
              <Flex justify="between">
                <Text size="1" color="gray">
                  Created
                </Text>
                <Text size="1">{formatDateTime(order.createdAt)}</Text>
              </Flex>
              <Flex justify="between">
                <Text size="1" color="gray">
                  Updated
                </Text>
                <Text size="1">{formatDateTime(order.updatedAt)}</Text>
              </Flex>
              <Link to="/orders" className="text-link">
                Return to all orders
              </Link>
            </Flex>
          </Card>
        </Flex>
      </Grid>
    </div>
  )
}
