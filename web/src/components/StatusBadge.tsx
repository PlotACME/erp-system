import { Badge } from '@radix-ui/themes'
import { titleCase } from '../utils/format'

const colors: Record<string, 'orange' | 'green' | 'red' | 'gray' | 'blue'> = {
  active: 'green',
  archived: 'gray',
  pending: 'orange',
  confirmed: 'blue',
  fulfilled: 'green',
  cancelled: 'red',
}

export function StatusBadge({ status }: { status: string }) {
  return (
    <Badge color={colors[status] ?? 'gray'} variant="soft" radius="full">
      {titleCase(status)}
    </Badge>
  )
}
