import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Calculator } from './Calculator'
import * as api from '../api/calculator'

describe('Calculator', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders with an initial display of 0', () => {
    render(<Calculator />)
    expect(screen.getByTestId('result-display')).toHaveTextContent('0')
  })

  it('builds up a number as digits are pressed', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByTestId('digit-2'))
    await user.click(screen.getByTestId('digit-3'))

    expect(screen.getByTestId('result-display')).toHaveTextContent('123')
  })

  it('performs a simple addition through the API', async () => {
    const user = userEvent.setup()
    vi.spyOn(api, 'calculate').mockResolvedValue({ result: 15 })

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByTestId('digit-0'))
    await user.click(screen.getByTestId('operator-add'))
    await user.click(screen.getByTestId('digit-5'))
    await user.click(screen.getByTestId('equals-button'))

    await waitFor(() => expect(screen.getByTestId('result-display')).toHaveTextContent('15'))
    expect(api.calculate).toHaveBeenCalledWith({ operation: 'add', a: 10, b: 5 })
  })

  it('chains operations like a real calculator (2 + 3 x 4 =)', async () => {
    const user = userEvent.setup()
    const spy = vi.spyOn(api, 'calculate')
    spy.mockResolvedValueOnce({ result: 5 }) // 2 + 3
    spy.mockResolvedValueOnce({ result: 20 }) // 5 x 4

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-2'))
    await user.click(screen.getByTestId('operator-add'))
    await user.click(screen.getByTestId('digit-3'))
    await user.click(screen.getByTestId('operator-multiply'))

    await waitFor(() => expect(screen.getByTestId('result-display')).toHaveTextContent('5'))

    await user.click(screen.getByTestId('digit-4'))
    await user.click(screen.getByTestId('equals-button'))

    await waitFor(() => expect(screen.getByTestId('result-display')).toHaveTextContent('20'))
    expect(spy).toHaveBeenNthCalledWith(1, { operation: 'add', a: 2, b: 3 })
    expect(spy).toHaveBeenNthCalledWith(2, { operation: 'multiply', a: 5, b: 4 })
  })

  it('computes square root immediately as a unary operation', async () => {
    const user = userEvent.setup()
    vi.spyOn(api, 'calculate').mockResolvedValue({ result: 7 })

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-4'))
    await user.click(screen.getByTestId('digit-9'))
    await user.click(screen.getByLabelText('Square root'))

    await waitFor(() => expect(screen.getByTestId('result-display')).toHaveTextContent('7'))
    expect(api.calculate).toHaveBeenCalledWith({ operation: 'sqrt', a: 49, b: undefined })
  })

  it('shows a loading indicator while a calculation is in flight', async () => {
    const user = userEvent.setup()
    let resolvePromise: (value: { result: number }) => void = () => {}
    vi.spyOn(api, 'calculate').mockReturnValue(
      new Promise((resolve) => {
        resolvePromise = resolve
      }),
    )

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByTestId('operator-add'))
    await user.click(screen.getByTestId('digit-2'))
    await user.click(screen.getByTestId('equals-button'))

    expect(screen.getByTestId('loading-spinner')).toBeInTheDocument()

    resolvePromise({ result: 3 })
    await waitFor(() => expect(screen.queryByTestId('loading-spinner')).not.toBeInTheDocument())
  })

  it('displays a backend error message', async () => {
    const user = userEvent.setup()
    vi.spyOn(api, 'calculate').mockRejectedValue(new api.ApiError('Division by zero'))

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-5'))
    await user.click(screen.getByTestId('operator-divide'))
    await user.click(screen.getByTestId('digit-0'))
    await user.click(screen.getByTestId('equals-button'))

    await waitFor(() => expect(screen.getByTestId('error-banner')).toHaveTextContent('Division by zero'))
  })

  it('displays a network error message', async () => {
    const user = userEvent.setup()
    vi.spyOn(api, 'calculate').mockRejectedValue(new api.NetworkError('Unable to reach the calculator service.'))

    render(<Calculator />)
    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByTestId('operator-add'))
    await user.click(screen.getByTestId('digit-2'))
    await user.click(screen.getByTestId('equals-button'))

    await waitFor(() =>
      expect(screen.getByTestId('error-banner')).toHaveTextContent('Unable to reach the calculator service.'),
    )
  })

  it('clears everything when AC is pressed', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.click(screen.getByTestId('digit-9'))
    await user.click(screen.getByTestId('operator-add'))
    await user.click(screen.getByText('AC'))

    expect(screen.getByTestId('result-display')).toHaveTextContent('0')
  })

  it('supports backspace to remove the last digit', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByTestId('digit-2'))
    await user.click(screen.getByLabelText('Backspace'))

    expect(screen.getByTestId('result-display')).toHaveTextContent('1')
  })

  it('toggles the sign of the current value', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.click(screen.getByTestId('digit-5'))
    await user.click(screen.getByLabelText('Toggle sign'))

    expect(screen.getByTestId('result-display')).toHaveTextContent('-5')
  })

  it('appends a decimal point only once', async () => {
    const user = userEvent.setup()
    render(<Calculator />)

    await user.click(screen.getByTestId('digit-1'))
    await user.click(screen.getByLabelText('Decimal point'))
    await user.click(screen.getByTestId('digit-5'))
    await user.click(screen.getByLabelText('Decimal point'))

    expect(screen.getByTestId('result-display')).toHaveTextContent('1.5')
  })
})
