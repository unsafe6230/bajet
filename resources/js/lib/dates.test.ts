import { describe, expect, test } from "bun:test";

import { currentMonth, monthEnd, monthLabel, monthName, shiftMonth, todayISO } from "./dates";

describe("dates", () => {
  test("current month follows the supplied clock", () => {
    expect(currentMonth(new Date(2026, 0, 15))).toBe("2026-01");
    expect(currentMonth(new Date(2026, 11, 1))).toBe("2026-12");
  });

  test("month navigation crosses year boundaries", () => {
    expect(shiftMonth("2026-01", -1)).toBe("2025-12");
    expect(shiftMonth("2025-12", 1)).toBe("2026-01");
    expect(shiftMonth("2026-01", 12)).toBe("2027-01");
  });

  test("labels and ends are Indonesian", () => {
    expect(monthLabel("2025-12")).toBe("Desember 2025");
    expect(monthName("2025-12")).toBe("Desember");
    expect(monthEnd("2026-02")).toBe("2026-02-28");
    expect(monthEnd("2026-01")).toBe("2026-01-31");
  });

  test("today is ISO without time", () => {
    expect(todayISO(new Date(2026, 0, 5))).toBe("2026-01-05");
  });
});
