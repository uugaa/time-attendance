/**
 * Нэвтрэлтийн шалгалт.
 *
 * ⚠ Энэ нь UI ТАВ ТУХ — жинхэнэ хамгаалалт backend дээр (§45).
 * Хэрэглэгч URL-ыг гараар бичсэн ч backend 401/403 буцаана.
 */
const PUBLIC_ROUTES = ['/login']

export default defineNuxtRouteMiddleware((to) => {
  const auth = useAuthStore()
  const isPublic = PUBLIC_ROUTES.includes(to.path)

  if (!auth.isAuthenticated && !isPublic) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }

  if (auth.isAuthenticated && isPublic) {
    return navigateTo('/')
  }

  // Админ тавьсан анхны нууц үгийг солих хүртэл бусад хуудас руу оруулахгүй
  if (auth.isAuthenticated && auth.mustChangePassword && to.path !== '/change-password') {
    return navigateTo('/change-password')
  }
})
