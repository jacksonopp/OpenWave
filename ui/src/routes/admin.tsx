import { createFileRoute, redirect } from '@tanstack/react-router'
import AdminLayout from '../components/admin/AdminLayout'

export const Route = createFileRoute('/admin')({
  beforeLoad: () => {
    const hasAuth = localStorage.getItem('jwtToken') || localStorage.getItem('adminKey');
    if (!hasAuth) {
      throw redirect({ to: '/login' })
    }
  },
  component: AdminLayout,
})
