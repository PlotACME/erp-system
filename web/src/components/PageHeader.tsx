import { Flex, Heading, Text } from '@radix-ui/themes'
import type { ReactNode } from 'react'

export function PageHeader({
  title,
  description,
  actions,
}: {
  title: string
  description: string
  actions?: ReactNode
}) {
  return (
    <Flex className="page-header" justify="between" align="start" gap="4" wrap="wrap">
      <div>
        <Heading size="7" weight="medium">
          {title}
        </Heading>
        <Text as="p" color="gray" size="2" mt="1">
          {description}
        </Text>
      </div>
      {actions ? <Flex gap="2">{actions}</Flex> : null}
    </Flex>
  )
}
