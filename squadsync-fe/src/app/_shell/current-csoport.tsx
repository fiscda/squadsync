"use client";

import { useEffect, useSyncExternalStore } from "react";

// The Csoport the current page belongs to when its path doesn't say so (an
// Esemény page), so the shell can mark it in the navigation.
let current: string | null = null;
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function set(value: string | null) {
  current = value;
  for (const listener of listeners) {
    listener();
  }
}

/** Rendered by a page to tell the shell which Csoport it belongs to. */
export function CurrentCsoport({ csoportId }: { csoportId: string }) {
  useEffect(() => {
    set(csoportId);
    return () => set(null);
  }, [csoportId]);
  return null;
}

export function useCurrentCsoport(): string | null {
  return useSyncExternalStore(
    subscribe,
    () => current,
    () => null,
  );
}
