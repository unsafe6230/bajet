import { describe, expect, test } from "bun:test";

import { formatAmountInput, formatMinor, formatMoney, minorFromWire, minorToWire, parseAmountInput } from "./money";

describe("money", () => {
  test("wire amounts become integer minor units", () => {
    expect(minorFromWire("1043912.00")).toBe(104391200);
    expect(minorFromWire("1043912.50")).toBe(104391250);
    expect(minorFromWire("-50000.00")).toBe(-5000000);
    expect(minorToWire(-5000000)).toBe("-50000.00");
  });

  test("rupiah drops ,00 and keeps cents when present", () => {
    expect(formatMoney("1043912.00")).toBe("Rp1.043.912");
    expect(formatMoney("1043912.50")).toBe("Rp1.043.912,50");
    expect(formatMinor(0)).toBe("Rp0");
  });

  test("a negative amount keeps the sign before Rp", () => {
    expect(formatMoney("-50000.00")).toBe("-Rp50.000");
    expect(formatMinor(-50)).toBe("-Rp0,50");
  });

  test("typed amounts accept dots and a comma decimal", () => {
    expect(parseAmountInput("1.043.912")).toBe(104391200);
    expect(parseAmountInput("50000,50")).toBe(5000050);
    expect(parseAmountInput("-50.000")).toBe(-5000000);
    expect(parseAmountInput("")).toBeNull();
    expect(parseAmountInput("abc")).toBeNull();
  });

  test("editable amounts round-trip through the parser", () => {
    expect(formatAmountInput(104391250)).toBe("1.043.912,50");
    expect(parseAmountInput(formatAmountInput(-5000000))).toBe(-5000000);
  });
});
