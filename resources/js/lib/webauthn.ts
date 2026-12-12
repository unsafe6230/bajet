import { z } from "zod";

import { requestJson } from "./http";

const passkeyLoginSchema = z.object({ ok: z.literal(true) });
const beginSchema = z.object({ publicKey: z.record(z.string(), z.unknown()) });

function decodeBase64Url(value: string): Uint8Array<ArrayBuffer> {
  const padded = value.replace(/-/g, "+").replace(/_/g, "/");
  const binary = atob(padded.padEnd(Math.ceil(padded.length / 4) * 4, "="));
  const bytes = new Uint8Array(new ArrayBuffer(binary.length));
  for (let index = 0; index < binary.length; index += 1) {
    bytes[index] = binary.charCodeAt(index);
  }
  return bytes;
}

function encodeBase64Url(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = "";
  for (const byte of bytes) {
    binary += String.fromCharCode(byte);
  }
  return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

export function passkeySupported(): boolean {
  return typeof window !== "undefined" && typeof window.PublicKeyCredential !== "undefined";
}

export async function loginWithPasskey(): Promise<void> {
  const begin = await requestJson("/api/v1/auth/passkeys/login/begin", beginSchema, { method: "POST" });
  const options = begin.publicKey as { challenge: string; timeout?: number; rpId?: string; userVerification?: string };
  const credential = (await navigator.credentials.get({
    publicKey: {
      challenge: decodeBase64Url(options.challenge),
      timeout: options.timeout,
      rpId: options.rpId,
      userVerification: "required",
    },
  })) as PublicKeyCredential | null;
  if (!credential) {
    throw new Error("Passkey dibatalkan.");
  }
  const assertion = credential.response as AuthenticatorAssertionResponse;
  await requestJson("/api/v1/auth/passkeys/login/finish", passkeyLoginSchema, {
    method: "POST",
    body: {
      id: credential.id,
      rawId: encodeBase64Url(credential.rawId),
      type: credential.type,
      response: {
        clientDataJSON: encodeBase64Url(assertion.clientDataJSON),
        authenticatorData: encodeBase64Url(assertion.authenticatorData),
        signature: encodeBase64Url(assertion.signature),
        userHandle: assertion.userHandle ? encodeBase64Url(assertion.userHandle) : null,
      },
      clientExtensionResults: credential.getClientExtensionResults(),
    },
  });
}
