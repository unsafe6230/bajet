const cookieName = "bajet_csrf";
const headerName = "X-CSRF-Token";

export function readCookie(name: string, source: string = document.cookie): string | undefined {
  for (const part of source.split(";")) {
    const [key, ...rest] = part.trim().split("=");
    if (key === name) {
      return decodeURIComponent(rest.join("="));
    }
  }
  return undefined;
}

/** The double-submit header the server compares against the cookie. */
export function csrfHeaders(source?: string): Record<string, string> {
  const token = readCookie(cookieName, source);
  return token ? { [headerName]: token } : {};
}

export const csrfCookie = cookieName;
export const csrfHeader = headerName;
