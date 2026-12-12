import {
  Button,
  Callout,
  Dialog,
  Flex,
  Text,
  TextArea,
  TextField,
} from '@radix-ui/themes'
import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../api/client'
import type { ProductFamily } from '../api/types'

export function FamilyDialog({
  open,
  onOpenChange,
  family,
  onSaved,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  family: ProductFamily | null
  onSaved: (family: ProductFamily) => void
}) {
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!open) return
    setError('')
    setName(family?.name ?? '')
    setDescription(family?.description ?? '')
  }, [open, family])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const input = { name, description }
      const saved = family
        ? await api.families.update(family.id, input)
        : await api.families.create(input)
      onSaved(saved)
      onOpenChange(false)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save the family.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Content maxWidth="480px">
        <Dialog.Title>{family ? 'Edit product family' : 'Add product family'}</Dialog.Title>
        <Dialog.Description size="2" color="gray">
          Families group related products in the catalogue.
        </Dialog.Description>
        <form onSubmit={handleSubmit}>
          <Flex direction="column" gap="3" mt="4">
            {error ? (
              <Callout.Root color="red" size="1">
                <Callout.Text>{error}</Callout.Text>
              </Callout.Root>
            ) : null}
            <label className="field">
              <Text as="span" size="2" weight="medium">
                Family name
              </Text>
              <TextField.Root
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="e.g. Essentials"
                required
              />
            </label>
            <label className="field">
              <Text as="span" size="2" weight="medium">
                Description
              </Text>
              <TextArea
                value={description}
                onChange={(event) => setDescription(event.target.value)}
                placeholder="What belongs in this family?"
                rows={3}
              />
            </label>
          </Flex>
          <Flex gap="3" mt="5" justify="end">
            <Dialog.Close>
              <Button variant="soft" color="gray" type="button" disabled={busy}>
                Cancel
              </Button>
            </Dialog.Close>
            <Button type="submit" loading={busy}>
              {family ? 'Save changes' : 'Create family'}
            </Button>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  )
}
