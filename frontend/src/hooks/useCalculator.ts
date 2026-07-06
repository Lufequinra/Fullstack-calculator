import { useState } from 'react'
import { calculate, ApiError, NetworkError } from '../api/calculator'
import type { Operation } from '../types/calculator'

const MAX_DIGITS = 15

interface UseCalculatorResult {
  display: string
  activeOperation: Operation | null
  loading: boolean
  error: string | null
  pressDigit: (digit: string) => void
  pressDecimal: () => void
  pressOperator: (op: Operation) => void
  pressUnary: (op: Operation) => void
  pressEquals: () => void
  pressToggleSign: () => void
  pressBackspace: () => void
  pressClear: () => void
}

/**
 * Drives a traditional keypad-style calculator: digits are entered one at a
 * time, an operator is chosen, a second number is entered, and "=" submits
 * the pending calculation. Every actual computation — including chained
 * operations (e.g. 2 + 3 x 4 =) — is delegated to the backend REST API;
 * this hook only tracks what to send and when.
 */
export function useCalculator(): UseCalculatorResult {
  const [display, setDisplay] = useState('0')
  const [storedValue, setStoredValue] = useState<number | null>(null)
  const [pendingOp, setPendingOp] = useState<Operation | null>(null)
  const [overwrite, setOverwrite] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  /** Calls the API and centralizes loading/error handling for every keypad action. */
  async function runCalculation(op: Operation, a: number, b?: number): Promise<number | null> {
    setLoading(true)
    setError(null)
    try {
      const response = await calculate({ operation: op, a, b })
      return response.result
    } catch (err) {
      if (err instanceof ApiError || err instanceof NetworkError) {
        setError(err.message)
      } else {
        setError('Something went wrong. Please try again.')
      }
      return null
    } finally {
      setLoading(false)
    }
  }

  function pressDigit(digit: string) {
    if (error) setError(null)
    if (overwrite) {
      setDisplay(digit)
      setOverwrite(false)
      return
    }
    if (display === '0') {
      setDisplay(digit)
      return
    }
    if (display.replace('-', '').replace('.', '').length >= MAX_DIGITS) {
      return
    }
    setDisplay(display + digit)
  }

  function pressDecimal() {
    if (error) setError(null)
    if (overwrite) {
      setDisplay('0.')
      setOverwrite(false)
      return
    }
    if (!display.includes('.')) {
      setDisplay(display + '.')
    }
  }

  function pressToggleSign() {
    if (display === '0') return
    setDisplay(display.startsWith('-') ? display.slice(1) : '-' + display)
  }

  function pressBackspace() {
    if (error) setError(null)
    if (overwrite) return
    if (display.length <= 1 || (display.length === 2 && display.startsWith('-'))) {
      setDisplay('0')
      return
    }
    setDisplay(display.slice(0, -1))
  }

  function pressClear() {
    setDisplay('0')
    setStoredValue(null)
    setPendingOp(null)
    setOverwrite(false)
    setError(null)
  }

  async function pressOperator(op: Operation) {
    const current = Number(display)

    if (pendingOp !== null && !overwrite) {
      const result = await runCalculation(pendingOp, storedValue ?? 0, current)
      if (result === null) return
      setStoredValue(result)
      setDisplay(formatResult(result))
    } else {
      setStoredValue(current)
    }

    setPendingOp(op)
    setOverwrite(true)
  }

  async function pressUnary(op: Operation) {
    const current = Number(display)
    const result = await runCalculation(op, current)
    if (result === null) return
    setDisplay(formatResult(result))
    setOverwrite(true)
  }

  async function pressEquals() {
    if (pendingOp === null || storedValue === null) return

    const b = Number(display)
    const result = await runCalculation(pendingOp, storedValue, b)
    if (result === null) return

    setDisplay(formatResult(result))
    setStoredValue(null)
    setPendingOp(null)
    setOverwrite(true)
  }

  return {
    display,
    activeOperation: pendingOp,
    loading,
    error,
    pressDigit,
    pressDecimal,
    pressOperator,
    pressUnary,
    pressEquals,
    pressToggleSign,
    pressBackspace,
    pressClear,
  }
}

/** Formats a numeric result for display, trimming floating-point noise. */
export function formatResult(value: number): string {
  if (Number.isInteger(value)) {
    return value.toString()
  }
  return Number(value.toFixed(10)).toString()
}
