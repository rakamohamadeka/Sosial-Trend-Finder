export default defineNuxtRouteMiddleware(async (to) => {
  const auth = useAuthStore()
  await auth.init()

  const publicPages = ['/login', '/register']

  if (!auth.isAuthenticated && !publicPages.includes(to.path)) {
    return navigateTo('/login')
  }
  if (auth.isAuthenticated && publicPages.includes(to.path)) {
    return navigateTo('/')
  }
})