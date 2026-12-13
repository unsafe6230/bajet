import { afterEach, describe, expect, test } from "bun:test";

import { ensureSession, invoke, isDesktop, PlatformError, resetSessionCache, storeToken } from "./platform";

function setWindow(value: unknown): void {
  Object.defineProperty(globalThis, "window", { value, configurable: true, writable: true });
}

afterEach(() => {
  Reflect.deleteProperty(globalThis, "window");
  resetSessionCache();
});

describe("isDesktop", () => {
  test("is false without a window", () => {
    expect(isDesktop()).toBe(false);
  });

  test("is false in a plain browser", () => {
    setWindow({ location: { href: "http://localhost:5173" } });
    expect(isDesktop()).toBe(false);
  });

  test("detects both Tauri globals", () => {
    setWindow({ __TAURI_INTERNALS__: {} });
    expect(isDesktop()).toBe(true);
    setWindow({ __TAURI__: {} });
    expect(isDesktop()).toBe(true);
  });
});

describe("invoke adapter", () => {
  test("rejects with a typed error instead of throwing ReferenceError in a browser", async () => {
    setWindow({});
    const failure = invoke("bajet_version").catch((cause: unknown) => cause);
    const cause = await failure;
    expect(cause).toBeInstanceOf(PlatformError);
    expect((cause as PlatformError).code).toBe("not_desktop");
  });

  test("storeToken does not touch a missing Tauri runtime", async () => {
    setWindow({});
    await expect(storeToken("token", "http://localhost:8080")).rejects.toMatchObject({ code: "not_desktop" });
  });

  test("loads the session through the injected runtime", async () => {
    const calls: string[] = [];
    setWindow({
      __TAURI_INTERNALS__: {
        invoke: async (command: string) => {
          calls.push(command);
          if (command === "bajet_auth_load") {
            return { token: "secret", server: "http://localhost:8080", backend: "file" };
          }
          return null;
        },
      },
    });
    expect(await ensureSession()).toEqual({ token: "secret", server: "http://localhost:8080", backend: "file" });
    expect(calls).toEqual(["bajet_auth_load"]);
  });
});
