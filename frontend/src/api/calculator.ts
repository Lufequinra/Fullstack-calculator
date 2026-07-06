import type { ApiErrorResponse, CalculateRequest, CalculateResponse } from '../types/calculator'

// Configurable via VITE_API_BASE_URL so the same build can point at
// different backends (local dev, Docker Compose, staging).
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'

/** Thrown when the API responds with a handled error (4xx/5xx JSON body). */
export class ApiError extends Error {}

/** Thrown when the request could not be completed at all (network failure). */
export class NetworkError extends Error {}

/**
 * Calls POST /api/calculate on the backend.
 *
 * Throws ApiError for well-formed error responses (e.g. division by zero)
 * and NetworkError if the request fails outright (backend unreachable,
 * DNS failure, CORS, etc.).
 */
export async function calculate(request: CalculateRequest): Promise<CalculateResponse> {
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/calculate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(request),
    })
  } catch {
    throw new NetworkError('Unable to reach the calculator service. Please check your connection.')
  }

  let body: unknown
  try {
    body = await response.json()
  } catch {
    throw new ApiError('The server returned an unexpected response.')
  }

  if (!response.ok) {
    const message = (body as ApiErrorResponse)?.error ?? 'An unknown error occurred.'
    throw new ApiError(message)
  }

  return body as CalculateResponse
}
