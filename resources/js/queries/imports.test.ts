import { describe, expect, mock, test } from "bun:test";

mock.module("@nuxt/ui/composables/useToast", () => ({ useToast: () => ({ add: () => undefined }) }));

const { importStatusColor, importStatusLabel } = await import("./imports");
type ImportStatus = "parsing" | "needs_review" | "committed" | "failed";

describe("import status mapper", () => {
  test("every import status has an Indonesian day-to-day label", () => {
    const labels: Record<ImportStatus, string> = {
      parsing: "Sedang dibaca",
      needs_review: "Perlu dicek",
      committed: "Selesai",
      failed: "Gagal",
    };
    for (const [status, label] of Object.entries(labels)) {
      expect(importStatusLabel(status as ImportStatus)).toBe(label);
    }
  });

  test("status colors separate reading, review, done, and failure", () => {
    expect(importStatusColor("parsing")).toBe("warning");
    expect(importStatusColor("needs_review")).toBe("info");
    expect(importStatusColor("committed")).toBe("success");
    expect(importStatusColor("failed")).toBe("error");
  });
});
