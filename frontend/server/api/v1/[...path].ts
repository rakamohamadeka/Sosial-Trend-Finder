export default defineEventHandler((event) => {
  const { apiBase } = useRuntimeConfig(event)
  if (!apiBase) {
    throw createError({ statusCode: 500, statusMessage: 'API base is not configured' })
  }

  const path = getRouterParam(event, 'path')
  const search = getRequestURL(event).search
  return proxyRequest(event, `${apiBase}/api/v1/${path}${search}`)
})