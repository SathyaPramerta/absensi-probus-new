import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/login' },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/auth/LoginView.vue'),
      meta: { title: 'Login Staf — Absensi Probus', guestOnly: true },
    },
    {
      path: '/admin/login',
      name: 'admin.login',
      component: () => import('@/views/auth/AdminLoginView.vue'),
      meta: { title: 'Login Admin — Absensi Probus', guestOnly: true },
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('@/views/staff/StaffDashboardView.vue'),
      meta: { title: 'Dashboard Staf — Absensi Probus', requiresAuth: true, role: 'staff' },
    },
    {
      path: '/leaves',
      name: 'leaves.index',
      component: () => import('@/views/staff/LeavesView.vue'),
      meta: { title: 'Cuti & Izin — Absensi Probus', requiresAuth: true, role: 'staff' },
    },
    {
      path: '/supervisor/leaves',
      name: 'supervisor.leaves',
      component: () => import('@/views/supervisor/SupervisorLeavesView.vue'),
      meta: {
        title: 'Persetujuan Cuti Tim — Absensi Probus',
        requiresAuth: true,
        role: 'staff',
        requiresLeader: true,
      },
    },
    {
      path: '/pin/edit',
      name: 'pin.edit',
      component: () => import('@/views/staff/EditPinView.vue'),
      meta: { title: 'Ubah PIN — Absensi Probus', requiresAuth: true, role: 'staff' },
    },
    {
      path: '/admin/dashboard',
      name: 'admin.dashboard',
      component: () => import('@/views/admin/AdminDashboardView.vue'),
      meta: { title: 'Dashboard Admin — Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/attendances',
      name: 'admin.attendances',
      component: () => import('@/views/admin/AdminAttendancesView.vue'),
      meta: { title: 'Rekap Presensi — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/leaves',
      name: 'admin.leaves',
      component: () => import('@/views/admin/AdminLeavesView.vue'),
      meta: { title: 'Monitoring Cuti — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/departments',
      name: 'admin.departments',
      component: () => import('@/views/admin/DepartmentsView.vue'),
      meta: { title: 'Departemen — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/positions',
      name: 'admin.positions',
      component: () => import('@/views/admin/PositionsView.vue'),
      meta: { title: 'Jabatan — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/work-schedules',
      name: 'admin.work-schedules',
      component: () => import('@/views/admin/WorkSchedulesView.vue'),
      meta: { title: 'Jadwal Kerja — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/users',
      name: 'admin.users',
      component: () => import('@/views/admin/UsersView.vue'),
      meta: { title: 'Manajemen Staf — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/office-locations',
      name: 'admin.office-locations',
      component: () => import('@/views/admin/OfficeLocationsView.vue'),
      meta: { title: 'Lokasi Kantor & Mode — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/public-holidays',
      name: 'admin.public-holidays',
      component: () => import('@/views/admin/PublicHolidaysView.vue'),
      meta: { title: 'Hari Libur Nasional — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/reminders',
      name: 'admin.reminders',
      component: () => import('@/views/admin/RemindersView.vue'),
      meta: { title: 'Pengumuman — Admin Absensi Probus', requiresAuth: true, role: 'admin' },
    },
    {
      path: '/admin/password/edit',
      name: 'admin.password.edit',
      component: () => import('@/views/admin/AdminEditPasswordView.vue'),
      meta: { title: 'Ganti Password Admin — Absensi Probus', requiresAuth: true, role: 'admin' },
    },
  ],
})

router.beforeEach((to) => {
  const auth = useAuthStore()

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return to.meta.role === 'admin' ? { name: 'admin.login' } : { name: 'login' }
  }

  if (to.meta.role && auth.isAuthenticated) {
    if (to.meta.role === 'admin' && !auth.isAdmin) return { name: 'dashboard' }
    if (to.meta.role === 'staff' && !auth.isStaff) return { name: 'admin.dashboard' }
  }

  if (to.meta.requiresLeader && !auth.isLeader) {
    return { name: 'dashboard' }
  }

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return auth.isAdmin ? { name: 'admin.dashboard' } : { name: 'dashboard' }
  }

  return true
})

router.afterEach((to) => {
  if (to.meta?.title) {
    document.title = to.meta.title
  }
})

export default router
