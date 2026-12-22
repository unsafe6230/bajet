import { describe, expect, test } from "bun:test";

import {
  calendarEvents,
  calendarRange,
  eventsByDate,
  isValidISODate,
  isoDate,
  monthDays,
  parseISO,
  shiftCalendarDate,
  weekDays,
} from "./calendar";
import type { CalendarData } from "./contracts/reminders";

describe("calendar date helpers", () => {
  test("validates ISO dates including leap years", () => {
    expect(isValidISODate("2026-02-28")).toBe(true);
    expect(isValidISODate("2024-02-29")).toBe(true);
    expect(isValidISODate("2026-02-29")).toBe(false);
    expect(isValidISODate("2026-13-01")).toBe(false);
  });

  test("week starts on Monday and has seven days", () => {
    const days = weekDays(parseISO("2026-12-22"));
    expect(days.map(isoDate)).toEqual([
      "2026-12-21",
      "2026-12-22",
      "2026-12-23",
      "2026-12-24",
      "2026-12-25",
      "2026-12-26",
      "2026-12-27",
    ]);
  });

  test("month grid covers six weeks and contains the whole month", () => {
    const days = monthDays(parseISO("2026-02-15"));
    expect(days.length).toBe(42);
    expect(days[0] && isoDate(days[0])).toBe("2026-01-26");
    expect(days[41] && isoDate(days[41])).toBe("2026-03-08");
  });

  test("range and navigation follow the view", () => {
    expect(calendarRange("week", parseISO("2026-12-22"))).toEqual({ from: "2026-12-21", to: "2026-12-27" });
    expect(calendarRange("year", parseISO("2026-12-22"))).toEqual({ from: "2026-01-01", to: "2026-12-31" });
    expect(isoDate(shiftCalendarDate("month", parseISO("2026-01-31"), 1))).toBe("2026-02-28");
    expect(isoDate(shiftCalendarDate("week", parseISO("2026-12-28"), 1))).toBe("2027-01-04");
    expect(isoDate(shiftCalendarDate("year", parseISO("2024-02-29"), 1))).toBe("2025-02-28");
  });
});

describe("calendar events", () => {
  const data: CalendarData = {
    from: "2026-12-01",
    to: "2026-12-31",
    reminders: [
      {
        public_id: "rem_1",
        title: "Ganti oli",
        notes: "",
        date: "2026-12-20",
        due_on: "2026-12-20",
        recurrence: "monthly",
        repeat_every: 6,
        lead_days: 7,
        amount: "250000.00",
        category_public_id: null,
        category_name: null,
        is_active: true,
        last_done_on: null,
        completed_at: null,
      },
    ],
    schedules: [
      {
        public_id: "sch_1",
        name: "Listrik",
        date: "2026-12-20",
        due_on: "2026-12-20",
        frequency: "monthly",
        amount: "300000.00",
        memo: "",
        account_public_id: "acc_1",
        category_public_id: null,
        category_name: null,
      },
    ],
  };

  test("merges reminders before schedules on the same date", () => {
    const events = calendarEvents(data);
    expect(events.map((event) => event.kind)).toEqual(["reminder", "schedule"]);
    expect(events[0]?.key).toBe("reminder:rem_1:2026-12-20");
    const grouped = eventsByDate(events);
    expect(grouped.get("2026-12-20")?.length).toBe(2);
  });
});
