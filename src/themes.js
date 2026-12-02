// Theme loading: built-in presets or a user JSON file (which may `extends` a preset).
// Fonts and logos referenced by a custom theme are embedded as data URLs, so the
// report stays a single offline file.
import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { dirname, resolve, extname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const BUILTIN_DIR = join(dirname(fileURLToPath(import.meta.url)), 'themes');

export function listThemes() {
  return readdirSync(BUILTIN_DIR)
    .filter((f) => f.endsWith('.json'))
    .map((f) => JSON.parse(readFileSync(join(BUILTIN_DIR, f), 'utf8')))
    .map((t) => ({ name: t.name, description: t.description || '' }));
}

const MIME = {
  '.woff2': 'font/woff2', '.woff': 'font/woff', '.ttf': 'font/ttf', '.otf': 'font/otf',
  '.png': 'image/png', '.jpg': 'image/jpeg', '.jpeg': 'image/jpeg', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.gif': 'image/gif',
};

function dataUrl(path) {
  const mime = MIME[extname(path).toLowerCase()];
  if (!mime) throw new Error(`Unsupported file type for theme asset: ${path}`);
  return `data:${mime};base64,${readFileSync(path).toString('base64')}`;
}

// CSS values come from a file the user controls, but keep them from breaking out of their declaration.
const SAFE_CSS = /^[^;{}<>\\]*$/;
function checkCss(v, where) {
  if (typeof v !== 'string' || !SAFE_CSS.test(v)) throw new Error(`Invalid CSS value for ${where}: ${JSON.stringify(v)}`);
  return v;
}

function readBuiltin(name) {
  const p = join(BUILTIN_DIR, `${name}.json`);
  if (!/^[a-z0-9-]+$/i.test(name) || !existsSync(p)) return null;
  return JSON.parse(readFileSync(p, 'utf8'));
}

function merge(base, over) {
  return {
    ...base,
    ...over,
    colors: { ...base.colors, ...(over.colors || {}) },
    palette: over.palette || base.palette,
    font: { ...base.font, ...(over.font || {}) },
    headingFont: over.headingFont || base.headingFont || null,
  };
}

/**
 * @param {string} nameOrPath built-in name ("minimal") or path to a JSON theme
 * @param {{accent?: string}} overrides
 */
export function loadTheme(nameOrPath = 'minimal', overrides = {}) {
  let theme = readBuiltin(nameOrPath);
  let baseDir = BUILTIN_DIR;
  if (!theme) {
    const p = resolve(nameOrPath);
    if (!existsSync(p)) {
      const names = listThemes().map((t) => t.name).join(', ');
      throw new Error(`Unknown theme "${nameOrPath}". Built-in themes: ${names}. Or pass a path to a .json theme file.`);
    }
    const custom = JSON.parse(readFileSync(p, 'utf8'));
    baseDir = dirname(p);
    const parent = readBuiltin(custom.extends || 'minimal');
    if (!parent) throw new Error(`Theme ${p} extends unknown theme "${custom.extends}"`);
    theme = merge(parent, custom);
  }
  if (overrides.accent) {
    theme = merge(theme, { colors: { accent: overrides.accent, heroAccent: overrides.accent } });
    theme.palette = [overrides.accent, ...theme.palette.slice(1)];
  }

  for (const [k, v] of Object.entries(theme.colors)) checkCss(v, `colors.${k}`);
  theme.palette.forEach((v, i) => checkCss(v, `palette[${i}]`));
  checkCss(theme.radius || '16px', 'radius');

  const fontFaces = [];
  const addFont = (f, alias) => {
    if (!f) return null;
    checkCss(f.family, `${alias}.family`);
    const src = f.file ? dataUrl(resolve(baseDir, f.file)) : f.url;
    if (!src) return f.family;
    const name = `gw-${alias}`;
    fontFaces.push({ name, src, weight: f.weight || 'normal' });
    return `'${name}', ${f.family}`;
  };
  const fontFamily = addFont(theme.font, 'body');
  const headingFamily = theme.headingFont ? addFont(theme.headingFont, 'heading') : fontFamily;
  const logo = theme.logo ? (/^(https?:|data:)/.test(theme.logo) ? theme.logo : dataUrl(resolve(baseDir, theme.logo))) : null;

  return { ...theme, fontFamily, headingFamily, fontFaces, logo };
}
