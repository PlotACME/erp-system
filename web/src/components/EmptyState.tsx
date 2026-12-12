import { Flex, Text } from '@radix-ui/themes'
import type { ReactNode } from 'react'

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <Flex direction="column" align="center" gap="2" className="empty-state">
      <Text weight="medium" size="3">
        {title}
      </Text>
      <Text color="gray" size="2" align="center">
        {description}
      </Text>
      {action ? <div className="empty-state-action">{action}</div> : null}
    </Flex>
  )
}
