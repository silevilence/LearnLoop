interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export async function request<T>(
  path: string,
  options?: RequestInit,
): Promise<T> {
  let response: Response
  try {
    response = await fetch('/api/v1' + path, {
      ...options,
      headers:
        options?.body instanceof FormData
          ? options.headers
          : { 'Content-Type': 'application/json', ...options?.headers },
    })
  } catch (error) {
    if (error instanceof TypeError)
      throw new Error('无法连接学习服务，请检查网络后重试。')
    throw error
  }
  const body = (await response.json().catch(() => {
    throw new Error('服务暂时无法响应，请稍后重试。')
  })) as ApiEnvelope<T>
  if (!response.ok || body.code !== 0)
    throw new Error(body.message || '请求失败，请稍后重试。')
  return body.data
}
