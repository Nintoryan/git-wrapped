// Theme-agnostic CSS. Every colour comes from the custom properties set by the theme.
// The CSS itself lives in assets/styles.css, shared with the native (Go) build.
import { readFileSync } from 'node:fs';

export const STYLES = readFileSync(new URL('./assets/styles.css', import.meta.url), 'utf8');
