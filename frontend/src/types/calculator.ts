/** Operations supported by the backend. Must stay in sync with the Go API. */
export type Operation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'sqrt'
  | 'percentage'

/** Operations that only require a single operand ("a"). */
export const UNARY_OPERATIONS: readonly Operation[] = ['sqrt']

export function isUnary(operation: Operation): boolean {
  return UNARY_OPERATIONS.includes(operation)
}

export interface CalculateRequest {
  operation: Operation
  a: number
  b?: number
}

export interface CalculateResponse {
  result: number
}

export interface ApiErrorResponse {
  error: string
}
