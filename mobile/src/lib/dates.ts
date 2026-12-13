const monthNames = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
];

const shortMonthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

const monthPattern = /^(\d{4})-(0[1-9]|1[0-2])$/;

function pad(value: number): string {
  return value < 10 ? `0${value}` : String(value);
}

export function localDateISO(now: Date = new Date()): string {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function currentMonth(now: Date = new Date()): string {
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}`;
}

export function isMonth(value: string): boolean {
  return monthPattern.test(value);
}

export function shiftMonth(month: string, delta: number): string {
  const match = monthPattern.exec(month);
  if (!match) {
    throw new Error(`invalid month: ${month}`);
  }
  const absolute = Number(match[1]) * 12 + (Number(match[2]) - 1) + delta;
  const year = Math.floor(absolute / 12);
  const index = ((absolute % 12) + 12) % 12;
  return `${year}-${pad(index + 1)}`;
}

export function monthLabel(month: string): string {
  const match = monthPattern.exec(month);
  if (!match) {
    return month;
  }
  return `${monthNames[Number(match[2]) - 1]} ${match[1]}`;
}

export function shortMonthLabel(month: string): string {
  const match = monthPattern.exec(month);
  if (!match) {
    return month;
  }
  return `${shortMonthNames[Number(match[2]) - 1]} ${match[1]}`;
}

export function dateLabel(iso: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso);
  if (!match) {
    return iso;
  }
  const day = Number(match[3]);
  return `${day} ${shortMonthNames[Number(match[2]) - 1]} ${match[1]}`;
}
