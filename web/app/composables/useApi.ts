import type { ResponseWrapper, ValidationError } from '~~/shared/types/api'

/**
 * API дуудлагын ЦОРЫН ГАНЦ гарц (§45).
 *
 * - токен залгах
 * - 401 үед автомат refresh, дараа нь дахин оролдох
 * - `ResponseWrapper`-ийг задалж, зөвхөн `result`-ыг буцаах
 *
 * Pinia store нь `ResponseWrapper`-ийн хэлбэрийг МЭДЭХГҮЙ байх ёстой.
 */

export class ApiError extends Error {
  code: number
  errCode?: string
  validErrors: ValidationError[]

  constructor(message: string, code: number, errCode?: string, validErrors: ValidationError[] = []) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.errCode = errCode
    this.validErrors = validErrors
  }

  /** Талбарын алдааг `{ field: message }` хэлбэрээр — формд шууд тавихад. */
  fieldErrors(): Record<string, string> {
    const out: Record<string, string> = {}
    for (const e of this.validErrors) {
      out[e.field] = e.param || validationMessage(e.tag)
    }
    return out
  }
}

function validationMessage(tag: string): string {
  const messages: Record<string, string> = {
    required: 'Заавал бөглөнө үү',
    min: 'Хэт богино байна',
    max: 'Хэт урт байна',
    email: 'И-мэйл хаяг буруу байна',
    datetime: 'Огнооны формат буруу (ЖЖЖЖ-СС-ӨӨ)',
    duplicate: 'Ижил утга бүртгэгдсэн байна',
    oneof: 'Сонголт буруу байна',
    alphanum: 'Зөвхөн латин үсэг ба тоо',
  }
  return messages[tag] || 'Утга буруу байна'
}

// Зэрэг явж буй олон хүсэлт 401 болоход refresh нэг л удаа ажиллана.
let refreshing: Promise<boolean> | null = null

export function useApi() {
  const config = useRuntimeConfig()
  const auth = useAuthStore()

  async function request<T>(path: string, body: unknown = {}, retry = true): Promise<T> {
    const headers: Record<string, string> = { 'Content-Type': 'application/json' }
    if (auth.accessToken) {
      headers.Authorization = `Bearer ${auth.accessToken}`
    }

    let raw: ResponseWrapper<T>
    try {
      raw = await $fetch<ResponseWrapper<T>>(path, {
        baseURL: config.public.apiBase,
        method: 'POST',
        headers,
        body,
        // Алдааны биетийг өөрсдөө задлах тул $fetch-ийг шидүүлэхгүй
        ignoreResponseError: true,
      })
    } catch (e) {
      // Сүлжээ тасарсан — талбай дээр байнга тохиолдоно (§4)
      throw new ApiError('Сервертэй холбогдож чадсангүй. Сүлжээгээ шалгана уу', 0)
    }

    if (raw?.status === 'success') {
      return raw.result
    }

    const code = raw?.code ?? 500
    const errCode = raw?.err_code

    // Токены хугацаа дууссан — нэг удаа сэргээгээд дахин оролдоно
    if (code === 401 && retry && auth.refreshToken && path !== '/auth/refresh') {
      const ok = await runRefresh()
      if (ok) return request<T>(path, body, false)
      auth.clear()
      await navigateTo('/login')
    }

    throw new ApiError(
      raw?.message || 'Тодорхойгүй алдаа гарлаа',
      code,
      errCode,
      raw?.valid_error ?? [],
    )
  }

  async function runRefresh(): Promise<boolean> {
    if (!refreshing) {
      refreshing = auth.refresh().finally(() => {
        refreshing = null
      })
    }
    return refreshing
  }

  return { request }
}
