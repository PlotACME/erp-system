import { describe, expect, it } from 'vitest'
import { formatCurrency, initials, titleCase } from './format'

describe('format helpers', () => {
  it('formats integer cents as currency', () => {
    expect(formatCurrency(1299900, 'USD')).toContain('12,999')
  })

  it('turns status and role values into readable labels', () => {
    expect(titleCase('everyday_goods')).toBe('Everyday Goods')
    expect(titleCase('pending')).toBe('Pending')
  })

  it('builds initials from a person name', () => {
    expect(initials('ACME Administrator')).toBe('AA')
    expect(initials('Ada')).toBe('A')
  })
})
