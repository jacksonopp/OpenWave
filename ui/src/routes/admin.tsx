import { createFileRoute, redirect } from '@tanstack/react-router'
import AdminLayout from '../components/admin/AdminLayout'

export const Route = createFileRoute('/admin')({
  beforeLoad: () => {
    if (!localStorage.getItem('adminKey')) {
      throw redirect({ to: '/login' })
    }
  },
  component: AdminLayout,
})
