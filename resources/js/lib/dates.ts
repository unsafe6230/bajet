const monthNames = [
  "Januari",
  "Februari",
  "Maret",
  "April",
  "Mei",
  "Juni",
  "Juli",
  "Agustus",
  "September",
  "Oktober",
  "November",
  "Desember",
] as const;

export function currentMonth(now: Date = new Date()): string {
  const month = `${now.getMonth() + 1}`.padStart(2, "0");
  return `${now.getFullYear()}-${month}`;
}

export function shiftMonth(month: string, delta: number): string {
  const [yearPart, monthPart] = month.split("-");
  const year = Number(yearPart);
  const monthIndex = Number(monthPart) - 1;
  const shifted = new Date(Date.UTC(year, monthIndex + delta, 1));
  const nextMonth = `${shifted.getUTCMonth() + 1}`.padStart(2, "0");
  return `${shifted.getUTCFullYear()}-${nextMonth}`;
}

export function monthName(month: string): string {
  const [, monthPart] = month.split("-");
  return monthNames[Number(monthPart) - 1] ?? month;
}

export function monthLabel(month: string): string {
  const [yearPart] = month.split("-");
  const name = monthName(month);
  return name === month ? month : `${name} ${yearPart}`;
}

export function monthEnd(month: string): string {
  const [yearPart, monthPart] = month.split("-");
  const day = new Date(Date.UTC(Number(yearPart), Number(monthPart), 0)).getUTCDate();
  return `${month}-${String(day).padStart(2, "0")}`;
}

export function todayISO(now: Date = new Date()): string {
  const month = `${now.getMonth() + 1}`.padStart(2, "0");
  const day = `${now.getDate()}`.padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

export function isValidMonth(month: string): boolean {
  return /^\d{4}-(0[1-9]|1[0-2])$/.test(month);
}

export function shortDate(value: string): string {
  const [year, month, day] = value.split("-");
  return `${day ?? ""}/${month ?? ""}/${year ?? ""}`;
}

export function relativeTime(value: string, now: Date = new Date()): string {
  const moment = new Date(value);
  if (Number.isNaN(moment.getTime())) {
    return "—";
  }
  const seconds = Math.round((now.getTime() - moment.getTime()) / 1000);
  if (seconds < 60) {
    return "baru saja";
  }
  if (seconds < 3600) {
    return `${Math.floor(seconds / 60)} menit lalu`;
  }
  if (seconds < 86400) {
    return `${Math.floor(seconds / 3600)} jam lalu`;
  }
  return `${Math.floor(seconds / 86400)} hari lalu`;
}
