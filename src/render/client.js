// Tiny in-page script: navigation (keys, swipe, dots, hash) and the count-up.
// The script itself lives in assets/client.js, shared with the native (Go) build.
import { readFileSync } from 'node:fs';

export const CLIENT_JS = readFileSync(new URL('./assets/client.js', import.meta.url), 'utf8');
