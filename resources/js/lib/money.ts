const wirePattern = /^-?\d+(?:\.(\d{1,2}))?$/;

/** Parses the wire money format ("1043912.50") into integer minor units. */
export function minorFromWire(value: string): number {
  const match = wirePattern.exec(value.trim());
  if (!match) {
    throw new Error(`invalid money: ${value}`);
  }
  const negative = value.trim().startsWith("-");
  const [units, fraction = ""] = value.trim().replace("-", "").split(".");
  const minor = Number(units) * 100 + Number(fraction.padEnd(2, "0"));
  return negative ? -minor : minor;
}

export function minorToWire(minor: number): string {
  const negative = minor < 0;
  const absolute = Math.abs(Math.trunc(minor));
  const units = Math.floor(absolute / 100);
  const cents = absolute % 100;
  return `${negative ? "-" : ""}${units}.${String(cents).padStart(2, "0")}`;
}

function groupThousands(value: string): string {
  return value.replace(/\B(?=(\d{3})+(?!\d))/g, ".");
}

/** Formats integer minor units as Rupiah with dot thousands and optional comma cents. */
export function formatMinor(minor: number): string {
  const negative = minor < 0;
  const absolute = Math.abs(Math.trunc(minor));
  const units = groupThousands(String(Math.floor(absolute / 100)));
  const cents = absolute % 100;
  const fraction = cents === 0 ? "" : `,${String(cents).padStart(2, "0")}`;
  return `${negative ? "-" : ""}Rp${units}${fraction}`;
}

export interface ShortMoneyUnits {
  thousand: string;
  million: string;
  billion: string;
  trillion: string;
}

export function formatMinorShort(minor: number, units: ShortMoneyUnits): string {
  const negative = minor < 0;
  const absolute = Math.abs(minor);
  if (absolute < 100000) {
    return formatMinor(minor);
  }
  const rupiah = absolute / 100;
  const scales: readonly (readonly [number, string])[] = [
    [1_000_000_000_000, units.trillion],
    [1_000_000_000, units.billion],
    [1_000_000, units.million],
    [1_000, units.thousand],
  ];
  const scale = scales.find(([limit]) => rupiah >= limit);
  if (!scale) {
    return formatMinor(minor);
  }
  const [divisor, suffix] = scale;
  const value = (rupiah / divisor).toFixed(2).replace(".", ",");
  return `${negative ? "-" : ""}Rp${value} ${suffix}`;
}

/** Formats a wire amount ("1043912.50") for display. */
export function formatMoney(value: string): string {
  return formatMinor(minorFromWire(value));
}

/** Parses a typed amount ("1.043.912", "50000,50") into minor units. */
export function parseAmountInput(text: string): number | null {
  const trimmed = text.trim().replace(/\s/g, "");
  if (trimmed === "") {
    return null;
  }
  const negative = trimmed.startsWith("-");
  const body = trimmed.replace("-", "").replace(/\./g, "").replace(",", ".");
  if (!/^\d+(?:\.\d{1,2})?$/.test(body)) {
    return null;
  }
  const [units, fraction = ""] = body.split(".");
  const minor = Number(units) * 100 + Number(fraction.padEnd(2, "0"));
  return negative ? -minor : minor;
}

/** Formats an editable amount without the currency prefix. */
export function formatAmountInput(minor: number): string {
  const negative = minor < 0;
  const absolute = Math.abs(Math.trunc(minor));
  const units = groupThousands(String(Math.floor(absolute / 100)));
  const cents = absolute % 100;
  return `${negative ? "-" : ""}${units}${cents === 0 ? "" : `,${String(cents).padStart(2, "0")}`}`;
}

export function moneySum(values: readonly number[]): number {
  return values.reduce((total, value) => total + value, 0);
}
