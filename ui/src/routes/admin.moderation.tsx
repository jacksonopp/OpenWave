import { createFileRoute } from '@tanstack/react-router'
import ModerationPage from '../pages/admin/ModerationPage'

export const Route = createFileRoute('/admin/moderation')({
  component: ModerationPage,
})
