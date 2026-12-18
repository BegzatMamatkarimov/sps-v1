import { useState } from 'react'
import { API, ApiError } from './client'
import type { FileRef } from './achievements.types'

/**
 * Uploads a file with progress (fetch cannot report upload progress, XMLHttpRequest can).
 * Errors come back as ApiError, like every other request.
 */
export function uploadFile(file: File, onProgress: (percent: number) => void): Promise<FileRef> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', `${API}/uploads`)
    xhr.withCredentials = true
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100))
    }
    xhr.onerror = () => reject(new TypeError('network error'))
    xhr.onload = () => {
      let body: {
        error?: { code?: string; message?: string; fields?: Record<string, string> }
      } & Partial<FileRef> = {}
      try {
        body = JSON.parse(xhr.responseText) as typeof body
      } catch {
        // not JSON: generic error below
      }
      if (xhr.status >= 200 && xhr.status < 300 && body.id) {
        resolve({ id: body.id, name: body.name ?? file.name, url: body.url ?? '' })
        return
      }
      const e = body.error
      reject(
        new ApiError(xhr.status, e?.code ?? 'internal', e?.message ?? xhr.statusText, e?.fields),
      )
    }
    const form = new FormData()
    form.append('file', file)
    xhr.send(form)
  })
}

/** Upload state for a dropzone: progress while sending, the stored file afterwards. */
export function useUpload() {
  const [progress, setProgress] = useState<number | null>(null)
  const [error, setError] = useState<unknown>(null)

  async function upload(file: File): Promise<FileRef | null> {
    setError(null)
    setProgress(0)
    try {
      return await uploadFile(file, setProgress)
    } catch (e) {
      setError(e)
      return null
    } finally {
      setProgress(null)
    }
  }
  return { upload, progress, error, uploading: progress !== null, clearError: () => setError(null) }
}
