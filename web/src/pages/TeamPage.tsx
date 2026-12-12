import { Avatar, Callout, Card, Flex, Heading, Spinner, Table, Text } from '@radix-ui/themes'
import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { User } from '../api/types'
import { useAuth } from '../auth/AuthContext'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { formatDate, initials, titleCase } from '../utils/format'

export function TeamPage() {
  const { user } = useAuth()
  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    setLoading(true)
    api.users
      .list()
      .then((response) => {
        if (active) setUsers(response.items)
      })
      .catch((caught) => {
        if (active) {
          setError(caught instanceof Error ? caught.message : 'Could not load the team.')
        }
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  return (
    <div className="page">
      <PageHeader
        title="Team"
        description="People with access to the ACME-ERP workspace."
      />

      <Card className="section-card">
        {loading ? (
          <Flex justify="center" py="8">
            <Spinner size="3" />
          </Flex>
        ) : error ? (
          <Callout.Root color="orange">
            <Callout.Text>{error}</Callout.Text>
          </Callout.Root>
        ) : users.length === 0 ? (
          <EmptyState
            title="No accounts found"
            description="The authentication directory has no users yet."
          />
        ) : (
          <div className="table-scroll">
            <Table.Root size="2" variant="ghost">
              <Table.Header>
                <Table.Row>
                  <Table.ColumnHeaderCell>Person</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Email</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Role</Table.ColumnHeaderCell>
                  <Table.ColumnHeaderCell>Joined</Table.ColumnHeaderCell>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {users.map((member) => (
                  <Table.Row key={member.id}>
                    <Table.Cell>
                      <Flex align="center" gap="2">
                        <Avatar
                          size="2"
                          radius="full"
                          color={member.id === user?.id ? 'orange' : 'gray'}
                          fallback={initials(member.name)}
                        />
                        <Text size="2" weight="medium">
                          {member.name}
                          {member.id === user?.id ? ' (you)' : ''}
                        </Text>
                      </Flex>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2" color="gray">
                        {member.email}
                      </Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2">{titleCase(member.role)}</Text>
                    </Table.Cell>
                    <Table.Cell>
                      <Text size="2" color="gray">
                        {formatDate(member.createdAt)}
                      </Text>
                    </Table.Cell>
                  </Table.Row>
                ))}
              </Table.Body>
            </Table.Root>
          </div>
        )}
      </Card>

      <Card className="section-card account-card">
        <Heading size="3" weight="medium" mb="1">
          Your account
        </Heading>
        <Text as="p" size="2" color="gray">
          Signed in as {user?.name} ({user?.email}), {user ? titleCase(user.role) : ''}.
          Authentication tokens are issued by the ACME-ERP authentication function.
        </Text>
      </Card>
    </div>
  )
}
