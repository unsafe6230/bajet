import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import {
  addWire,
  editableToWire,
  formatMoney,
  formatMoneyInput,
  parseAmountInput,
  signWire,
} from '../src/lib/money';

describe('formatMoney', () => {
  it('groups thousands and drops a zero cent suffix', () => {
    expect(formatMoney('1043912.00')).toBe('Rp1.043.912');
    expect(formatMoney('0.00')).toBe('Rp0');
    expect(formatMoney('375000.00')).toBe('Rp375.000');
  });

  it('keeps cents when they are not zero and puts the sign before Rp', () => {
    expect(formatMoney('1043912.50')).toBe('Rp1.043.912,50');
    expect(formatMoney('-42500.00')).toBe('-Rp42.500');
  });

  it('formats an editable amount without the currency prefix', () => {
    expect(formatMoneyInput('1043912.00')).toBe('1.043.912');
    expect(formatMoneyInput('50000.50')).toBe('50.000,50');
  });

  it('rejects malformed wire values instead of guessing', () => {
    expect(() => formatMoney('1043912')).toThrow('invalid money');
    expect(() => formatMoney('1.043.912')).toThrow('invalid money');
  });
});

describe('parseAmountInput', () => {
  it('parses Indonesian grouping and decimals into wire strings', () => {
    expect(parseAmountInput('1.043.912')).toBe('1043912.00');
    expect(parseAmountInput('50000,5')).toBe('50000.50');
    expect(parseAmountInput(' 12 ')).toBe('12.00');
  });

  it('keeps the sign and rejects text', () => {
    expect(parseAmountInput('-42.500')).toBe('-42500.00');
    expect(parseAmountInput('')).toBeNull();
    expect(parseAmountInput('abc')).toBeNull();
  });
});

describe('send path', () => {
  it('returns strings, never numbers, for the amount sent to the API', () => {
    expect(editableToWire('1.043.912', 'out')).toBe('-1043912.00');
    expect(editableToWire('1.043.912', 'in')).toBe('1043912.00');
    expect(editableToWire('', 'out')).toBeNull();
    expect(signWire('10.00', true)).toBe('-10.00');
    expect(addWire('100.00', '-50000.00')).toBe('-49900.00');
  });

  it('does not coerce money through Number', () => {
    const source = readFileSync(join(__dirname, '../src/lib/money.ts'), 'utf8');
    expect(source).not.toMatch(/\bNumber\s*\(/);
    expect(source).not.toMatch(/\bparseFloat\s*\(/);
    expect(source).not.toMatch(/\bparseInt\s*\(/);
  });
});
