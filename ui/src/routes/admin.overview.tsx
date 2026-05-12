import { createFileRoute } from '@tanstack/react-router'
import OverviewPage from '../pages/admin/OverviewPage'

export const Route = createFileRoute('/admin/overview')({
  component: OverviewPage,
})
