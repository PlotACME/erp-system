import {
  ArchiveIcon,
  CubeIcon,
  ExclamationTriangleIcon,
  LayersIcon,
  PlusIcon,
  UpdateIcon,
} from '@radix-ui/react-icons'
import {
  Box,
  Button,
  Callout,
  Card,
  Flex,
  Grid,
  Heading,
  Spinner,
  Table,
  Text,
} from '@radix-ui/themes'
import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import type { DashboardSummary } from '../api/types'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'
import { formatCurrency, formatDate, formatNumber } from '../utils/format'

function StatCard({
  label,
  value,
  icon,
  hint,
  accent,
}: {
  label: string
  value: string
  icon: ReactNode
  hint: string
  accent?: boolean
}) {
  return (
    <Card className={`stat-card${accent ? ' stat-card--accent' : ''}`}>
      <Flex justify="between" align="start" gap="3">
        <Box>
          <Text as="p" size="1" color="gray" weight="medium" className="stat-label">
            {label}
          </Text>
          <Heading size="6" weight="medium" mt="2">
            {value}
          </Heading>
          <Text as="p" size="1" color="gray" mt="1">
            {hint}
          </Text>
        </Box>
        <div className="stat-icon">{icon}</div>
      </Flex>
    </Card>
  )
}

export function DashboardPage() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      setSummary(await api.dashboard.get())
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load the overview.')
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
        title="Overview"
        description="A live view of products, families and orders across ACME-ERP."
        actions={
          <>
            <Button variant="soft" color="gray" onClick={() => void load()} loading={loading}>
              <UpdateIcon /> Refresh
            </Button>
            <Button asChild>
              <Link to="/products?new=1">
                <PlusIcon /> Add product
              </Link>
            </Button>
          </>
        }
      />

      {error ? (
        <Callout.Root color="red" mb="4">
          <Callout.Text>{error}</Callout.Text>
        </Callout.Root>
      ) : null}

      {loading && !summary ? (
        <Flex justify="center" py="8">
          <Spinner size="3" />
        </Flex>
      ) : summary ? (
        <>
          <Grid columns={{ initial: '1', xs: '2', md: '4' }} gap="3">
            <StatCard
              label="Products"
              value={formatNumber(summary.productCount)}
              hint={`${summary.lowStockCount} low on stock`}
              icon={<CubeIcon width="20" height="20" />}
            />
            <StatCard
              label="Product families"
              value={formatNumber(summary.familyCount)}
              hint="Active groupings"
              icon={<LayersIcon width="20" height="20" />}
            />
            <StatCard
              label="Orders"
              value={formatNumber(summary.orderCount)}
              hint={`${summary.pendingOrderCount} awaiting confirmation`}
              icon={<ArchiveIcon width="20" height="20" />}
            />
            <StatCard
              label="Revenue"
              value={formatCurrency(summary.revenueCents)}
              hint="Excludes cancelled orders"
              icon={<UpdateIcon width="20" height="20" />}
              accent
            />
          </Grid>

          <Grid columns={{ initial: '1', lg: '2' }} gap="4" mt="4">
            <Card className="section-card">
              <Flex justify="between" align="center" mb="3">
                <Box>
                  <Heading size="4" weight="medium">
                    Recent orders
                  </Heading>
                  <Text as="p" size="1" color="gray">
                    The latest activity from the Orders API.
                  </Text>
                </Box>
                <Button asChild variant="soft" size="1">
                  <Link to="/orders">View all</Link>
                </Button>
              </Flex>
              {summary.recentOrders.length === 0 ? (
                <EmptyState
                  title="No orders yet"
                  description="Create an order to see it appear here."
                />
              ) : (
                <Table.Root size="1" variant="ghost">
                  <Table.Header>
                    <Table.Row>
                      <Table.ColumnHeaderCell>Order</Table.ColumnHeaderCell>
                      <Table.ColumnHeaderCell>Customer</Table.ColumnHeaderCell>
                      <Table.ColumnHeaderCell>Status</Table.ColumnHeaderCell>
                      <Table.ColumnHeaderCell align="right">Total</Table.ColumnHeaderCell>
                    </Table.Row>
                  </Table.Header>
                  <Table.Body>
                    {summary.recentOrders.map((order) => (
                      <Table.Row key={order.id}>
                        <Table.Cell>
                          <Text as="div" size="2" weight="medium">
                            {order.orderNumber}
                          </Text>
                          <Text as="div" size="1" color="gray">
                            {formatDate(order.createdAt)}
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
                          <StatusBadge status={order.status} />
                        </Table.Cell>
                        <Table.Cell align="right">
                          <Text size="2" weight="medium">
                            {formatCurrency(order.totalCents, order.currency)}
                          </Text>
                        </Table.Cell>
                      </Table.Row>
                    ))}
                  </Table.Body>
                </Table.Root>
              )}
            </Card>

            <Card className="section-card">
              <Flex justify="between" align="center" mb="3">
                <Box>
                  <Heading size="4" weight="medium">
                    Low stock
                  </Heading>
                  <Text as="p" size="1" color="gray">
                    Active products at or below 20 units.
                  </Text>
                </Box>
                <ExclamationTriangleIcon width="18" height="18" />
              </Flex>
              {summary.lowStockProducts.length === 0 ? (
                <EmptyState
                  title="Stock levels look healthy"
                  description="No active product is below the low-stock threshold."
                />
              ) : (
                <Flex direction="column" gap="3">
                  {summary.lowStockProducts.map((product) => (
                    <Flex key={product.id} justify="between" align="center" gap="3">
                      <Box>
                        <Text as="div" size="2" weight="medium">
                          {product.name}
                        </Text>
                        <Text as="div" size="1" color="gray">
                          {product.sku} · {product.familyName || 'No family'}
                        </Text>
                      </Box>
                      <Box className="stock-pill">
                        <Text size="1" weight="medium">
                          {product.stock} left
                        </Text>
                      </Box>
                    </Flex>
                  ))}
                </Flex>
              )}
            </Card>
          </Grid>
        </>
      ) : null}
    </div>
  )
}
