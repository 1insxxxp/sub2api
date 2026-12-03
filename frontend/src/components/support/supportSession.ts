function tokenUserId(token: string): number | null {
  try {
    const payload = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const claims = JSON.parse(atob(payload)) as { user_id?: unknown } | null
    const userId = claims?.user_id
    return typeof userId === 'number' && Number.isSafeInteger(userId) && userId > 0 ? userId : null
  } catch {
    return null
  }
}

export function isSupportSessionCurrent(token: string | null) {
  if (!token) return false
  let storedToken: string | null
  try {
    storedToken = localStorage.getItem('auth_token')
  } catch {
    return true
  }
  if (storedToken === token) return true
  if (!storedToken) return false
  // Token rotation in another tab preserves the account. The server verifies each request.
  const userId = tokenUserId(token)
  return userId !== null && tokenUserId(storedToken) === userId
}
