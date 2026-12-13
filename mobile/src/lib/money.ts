const wirePattern = /^(-?)(\d+)\.(\d{2})$/;
const inputPattern = /^\d+(?:\.\d{1,2})?$/;

function splitWire(value: string): { negative: boolean; units: string; cents: string } {
  const match = wirePattern.exec(value.trim());
  if (!match) {
    throw new Error(`invalid money: ${value}`);
  }
  return { negative: match[1] === '-', units: match[2]!, cents: match[3]! };
}

function groupThousands(value: string): string {
  return value.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

function stripLeadingZeros(value: string): string {
  return value.replace(/^0+(?=\d)/, '');
}

export function isWireMoney(value: string): boolean {
  return wirePattern.test(value.trim());
}

/** Formats a wire amount ("1043912.00") as Rupiah without trailing ",00". */
export function formatMoney(value: string): string {
  const { negative, units, cents } = splitWire(value);
  const fraction = cents === '00' ? '' : `,${cents}`;
  return `${negative ? '-' : ''}Rp${groupThousands(stripLeadingZeros(units))}${fraction}`;
}

/** Formats a wire amount for an editable field, without the currency prefix. */
export function formatMoneyInput(value: string): string {
  const { negative, units, cents } = splitWire(value);
  const fraction = cents === '00' ? '' : `,${cents}`;
  return `${negative ? '-' : ''}${groupThousands(stripLeadingZeros(units))}${fraction}`;
}

/** Parses a typed amount into the wire format. Returns null for an empty field. */
export function parseAmountInput(text: string): string | null {
  const trimmed = text.trim().replace(/\s/g, '');
  if (trimmed === '') {
    return null;
  }
  const negative = trimmed.startsWith('-');
  const body = trimmed
    .replace(/^[+-]/, '')
    .replace(/\./g, '')
    .replace(',', '.');
  if (!inputPattern.test(body)) {
    return null;
  }
  const [units, fraction = ''] = body.split('.');
  const cents = fraction.padEnd(2, '0');
  return `${negative ? '-' : ''}${stripLeadingZeros(units!)}.${cents}`;
}

function minorFromWire(value: string): bigint {
  const { negative, units, cents } = splitWire(value);
  const minor = BigInt(units) * 100n + BigInt(cents);
  return negative ? -minor : minor;
}

function wireFromMinor(minor: bigint): string {
  const negative = minor < 0n;
  const absolute = negative ? -minor : minor;
  const units = (absolute / 100n).toString();
  const cents = (absolute % 100n).toString().padStart(2, '0');
  return `${negative ? '-' : ''}${units}.${cents}`;
}

/** Adds two wire amounts; the result stays a string on the wire. */
export function addWire(value: string, delta: string): string {
  return wireFromMinor(minorFromWire(value) + minorFromWire(delta));
}

export function signWire(value: string, negative: boolean): string {
  const { units, cents } = splitWire(value);
  return `${negative ? '-' : ''}${units}.${cents}`;
}

export function wireAmount(minorText: string, negative: boolean): string {
  const parsed = parseAmountInput(minorText);
  if (!parsed) {
    return '0.00';
  }
  return signWire(parsed, negative);
}

export function isNegativeWire(value: string): boolean {
  return splitWire(value).negative && minorFromWire(value) !== 0n;
}

export function isZeroWire(value: string): boolean {
  return minorFromWire(value) === 0n;
}

export function wireToEditable(value: string): string {
  return formatMoneyInput(value);
}

export function editableToWire(text: string, direction: 'out' | 'in'): string | null {
  const parsed = parseAmountInput(text);
  if (!parsed) {
    return null;
  }
  return signWire(parsed, direction === 'out');
}
