import { useCalculator } from '../hooks/useCalculator'
import type { Operation } from '../types/calculator'
import styles from './Calculator.module.css'

const OPERATOR_SYMBOLS: Record<Operation, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
  power: 'xʸ',
  percentage: '%',
  sqrt: '√',
}

/** Traditional keypad calculator UI. Every button press either updates local
 * display state or triggers a call to the backend through useCalculator —
 * no arithmetic happens in this component. */
export function Calculator() {
  const {
    display,
    activeOperation,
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
  } = useCalculator()

  const disabled = loading

  return (
    <div className={styles.page}>
      <div className={styles.card} data-testid="calculator-card">
        <h1 className={styles.title}>Calculator</h1>

        <div className={styles.display} data-testid="result-display">
          <span className={styles.displayHistory}>
            {activeOperation ? OPERATOR_SYMBOLS[activeOperation] : '\u00A0'}
          </span>
          <span className={styles.displayValue}>{display}</span>
        </div>

        {loading && (
          <div className={styles.spinnerRow}>
            <span className={styles.spinner} data-testid="loading-spinner" />
          </div>
        )}

        {error && (
          <div className={styles.errorBanner} role="alert" data-testid="error-banner">
            {error}
          </div>
        )}

        <div className={styles.keypad}>
          <button type="button" className={`${styles.key} ${styles.keyUtility}`} onClick={pressClear} disabled={disabled}>
            AC
          </button>
          <button
            type="button"
            className={`${styles.key} ${styles.keyUtility}`}
            onClick={pressBackspace}
            disabled={disabled}
            aria-label="Backspace"
          >
            ⌫
          </button>
          <OperatorButton op="percentage" onPress={pressOperator} active={activeOperation === 'percentage'} disabled={disabled} />
          <OperatorButton op="divide" onPress={pressOperator} active={activeOperation === 'divide'} disabled={disabled} />

          <DigitButton value="7" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="8" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="9" onPress={pressDigit} disabled={disabled} />
          <OperatorButton op="multiply" onPress={pressOperator} active={activeOperation === 'multiply'} disabled={disabled} />

          <DigitButton value="4" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="5" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="6" onPress={pressDigit} disabled={disabled} />
          <OperatorButton op="subtract" onPress={pressOperator} active={activeOperation === 'subtract'} disabled={disabled} />

          <DigitButton value="1" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="2" onPress={pressDigit} disabled={disabled} />
          <DigitButton value="3" onPress={pressDigit} disabled={disabled} />
          <OperatorButton op="add" onPress={pressOperator} active={activeOperation === 'add'} disabled={disabled} />

          <button
            type="button"
            className={`${styles.key} ${styles.keyUtility}`}
            onClick={() => pressUnary('sqrt')}
            disabled={disabled}
            aria-label="Square root"
          >
            √
          </button>
          <button
            type="button"
            className={`${styles.key} ${styles.keyUtility}`}
            onClick={pressToggleSign}
            disabled={disabled}
            aria-label="Toggle sign"
          >
            ±
          </button>
          <DigitButton value="0" onPress={pressDigit} disabled={disabled} className={styles.keyZero} />
          <button type="button" className={`${styles.key} ${styles.keyDigit}`} onClick={pressDecimal} disabled={disabled} aria-label="Decimal point">
            .
          </button>

          <OperatorButton op="power" onPress={pressOperator} active={activeOperation === 'power'} disabled={disabled} />
          <button
            type="button"
            className={`${styles.key} ${styles.keyEquals}`}
            onClick={pressEquals}
            disabled={disabled}
            data-testid="equals-button"
          >
            =
          </button>
        </div>
      </div>
    </div>
  )
}

interface DigitButtonProps {
  value: string
  onPress: (digit: string) => void
  disabled: boolean
  className?: string
}

function DigitButton({ value, onPress, disabled, className }: DigitButtonProps) {
  return (
    <button
      type="button"
      className={`${styles.key} ${styles.keyDigit} ${className ?? ''}`}
      onClick={() => onPress(value)}
      disabled={disabled}
      data-testid={`digit-${value}`}
    >
      {value}
    </button>
  )
}

interface OperatorButtonProps {
  op: Operation
  onPress: (op: Operation) => void
  active: boolean
  disabled: boolean
}

function OperatorButton({ op, onPress, active, disabled }: OperatorButtonProps) {
  return (
    <button
      type="button"
      className={`${styles.key} ${styles.keyOperator} ${active ? styles.keyOperatorActive : ''}`}
      onClick={() => onPress(op)}
      disabled={disabled}
      data-testid={`operator-${op}`}
      aria-pressed={active}
    >
      {OPERATOR_SYMBOLS[op]}
    </button>
  )
}
