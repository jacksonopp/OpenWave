import { createFileRoute } from '@tanstack/react-router'
import RegistrationsPage from '../pages/admin/RegistrationsPage'

export const Route = createFileRoute('/admin/registrations')({
  component: RegistrationsPage,
})
