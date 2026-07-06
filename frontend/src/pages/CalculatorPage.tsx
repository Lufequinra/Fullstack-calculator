import { Calculator } from '../components/Calculator'

/** Page-level component. Kept thin — a real app would add routing,
 * layout chrome, etc. here without touching the Calculator component. */
export function CalculatorPage() {
  return <Calculator />
}
