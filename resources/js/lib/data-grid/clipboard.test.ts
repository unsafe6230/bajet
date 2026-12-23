import { describe, expect, test } from "bun:test";

import {
  cellsToTSV,
  clipboardEventWithContext,
  escapeTSVField,
  parseTSV,
  selectionToCells,
  selectionToClipboardEvent,
  serializeRangeToTSV,
  serializeRowsToTSV,
  serializeSelectionToTSV,
} from "./clipboard";
import type { DataGridColumn, DataGridSelection } from "./types";

interface Row {
  id: string;
  name: string;
  amount: number | null;
  note: string;
}

const rows: Row[] = [
  { id: "a", name: "Alpha", amount: 1000, note: "plain" },
  { id: "b", name: "Beta\tmax", amount: null, note: 'say "hi"' },
  { id: "c", name: "Gamma", amount: 2500, note: "line1\nline2" },
];

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", accessor: (row) => row.name },
  { id: "amount", header: "Amount", getValue: (row) => row.amount },
  { id: "note", header: "Note", accessor: (row) => row.note },
];

describe("TSV escaping and parsing", () => {
  test("escapes tabs, newlines, and quotes", () => {
    expect(escapeTSVField("plain")).toBe("plain");
    expect(escapeTSVField("a\tb")).toBe('"a\tb"');
    expect(escapeTSVField("a\nb")).toBe('"a\nb"');
    expect(escapeTSVField('a"b')).toBe('"a""b"');
  });

  test("parses LF, CRLF, trailing newlines, and quoted fields", () => {
    expect(parseTSV("")).toEqual([]);
    expect(parseTSV("a\tb\nc\td\n")).toEqual([
      ["a", "b"],
      ["c", "d"],
    ]);
    expect(parseTSV("a\tb\r\nc\td\r\n")).toEqual([
      ["a", "b"],
      ["c", "d"],
    ]);
    expect(parseTSV('"a\tb"\t"line1\nline2"\t"say ""hi"""\n')).toEqual([["a\tb", "line1\nline2", 'say "hi"']]);
    expect(parseTSV("a\t\tb")).toEqual([["a", "", "b"]]);
  });

  test("round-trips serialized ranges", () => {
    const tsv = serializeRangeToTSV(rows, columns, { startRow: 0, endRow: 2, startCol: 0, endCol: 2 });
    expect(parseTSV(tsv)).toEqual([
      ["Alpha", "1000", "plain"],
      ["Beta\tmax", "", 'say "hi"'],
      ["Gamma", "2500", "line1\nline2"],
    ]);
    expect(tsv.endsWith("\n")).toBe(false);
  });

  test("serializes rows and clamps ranges to available data", () => {
    expect(serializeRowsToTSV(rows.slice(0, 1), columns[0] ? [columns[0]] : [])).toBe("Alpha");
    expect(serializeRangeToTSV(rows, columns, { startRow: -2, endRow: 0, startCol: 1, endCol: 9 })).toBe("1000\tplain");
    expect(serializeRangeToTSV(rows, columns, { startRow: 5, endRow: 6, startCol: 0, endCol: 1 })).toBe("");
  });

  test("supports optional trailing newline and cells-to-TSV", () => {
    expect(cellsToTSV([["a", "b"]], { trailingNewline: true })).toBe("a\tb\n");
    expect(cellsToTSV([])).toBe("");
  });
});

describe("selection serialization", () => {
  const rangeSelection: DataGridSelection = {
    anchor: { rowIndex: 0, colIndex: 0 },
    focus: { rowIndex: 1, colIndex: 1 },
    rows: [],
  };
  const rowSelection: DataGridSelection = { anchor: null, focus: null, rows: ["c", "a"], rowAnchor: "c" };

  test("serializes cell and range selections", () => {
    expect(selectionToCells(rangeSelection, rows, columns, "range")).toEqual([
      ["Alpha", "1000"],
      ["Beta\tmax", ""],
    ]);
    expect(serializeSelectionToTSV(rangeSelection, rows, columns, "range")).toBe('Alpha\t1000\n"Beta\tmax"\t');
    expect(serializeSelectionToTSV(rangeSelection, rows, columns, "none")).toBe("");
  });

  test("serializes selected rows in table order", () => {
    expect(serializeSelectionToTSV(rowSelection, rows, columns, "row")).toBe(
      'Alpha\t1000\tplain\nGamma\t2500\t"line1\nline2"',
    );
    expect(clipboardEventWithContext(rowSelection, rows, columns, { mode: "row", rowIds: ["a", "b", "c"] })).toEqual({
      text: 'Alpha\t1000\tplain\nGamma\t2500\t"line1\nline2"',
      cells: [
        ["Alpha", "1000", "plain"],
        ["Gamma", "2500", "line1\nline2"],
      ],
    });
    expect(selectionToClipboardEvent(rangeSelection, rows, columns, "range")?.cells).toEqual([
      ["Alpha", "1000"],
      ["Beta\tmax", ""],
    ]);
    expect(selectionToClipboardEvent(rowSelection, rows, columns, "row")?.cells).toEqual([
      ["Alpha", "1000", "plain"],
      ["Gamma", "2500", "line1\nline2"],
    ]);
  });
});
