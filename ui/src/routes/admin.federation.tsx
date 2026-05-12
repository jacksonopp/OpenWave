import { createFileRoute } from '@tanstack/react-router'
import FederationPage from '../pages/admin/FederationPage'

export const Route = createFileRoute('/admin/federation')({
  component: FederationPage,
})
