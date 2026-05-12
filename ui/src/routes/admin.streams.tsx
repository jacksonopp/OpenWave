import { createFileRoute } from '@tanstack/react-router'
import StreamsPage from '../pages/admin/StreamsPage'

export const Route = createFileRoute('/admin/streams')({
  component: StreamsPage,
})
