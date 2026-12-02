// Thin, shell-free wrappers around the git binary.
// Every call goes through execFile/spawn with an argument array — no shell,
// so repo paths and refs can never be interpreted as commands.
import { execFile, spawn } from 'node:child_process';
import { createInterface } from 'node:readline';

const ENV = {
  ...process.env,
  GIT_TERMINAL_PROMPT: '0', // never hang waiting for credentials
  GIT_PAGER: 'cat',
  GIT_OPTIONAL_LOCKS: '0', // read-only: don't touch the index
};

const BASE = ['-c', 'core.quotepath=off', '-c', 'i18n.logOutputEncoding=UTF-8', '--no-pager'];

export function git(cwd, args) {
  return new Promise((resolve, reject) => {
    execFile('git', ['-C', cwd, ...BASE, ...args], { env: ENV, maxBuffer: 1 << 30, encoding: 'utf8' }, (err, stdout, stderr) => {
      if (err) {
        err.message = `git ${args[0]} failed in ${cwd}: ${(stderr || err.message).trim()}`;
        reject(err);
      } else resolve(stdout);
    });
  });
}

/** Stream a git command line by line (for big logs). */
export function gitLines(cwd, args, onLine) {
  return new Promise((resolve, reject) => {
    const child = spawn('git', ['-C', cwd, ...BASE, ...args], { env: ENV, stdio: ['ignore', 'pipe', 'pipe'] });
    let stderr = '';
    child.stderr.on('data', (d) => { stderr += d; });
    const rl = createInterface({ input: child.stdout, crlfDelay: Infinity });
    rl.on('line', onLine);
    child.on('error', reject);
    child.on('close', (code) => {
      if (code === 0) resolve();
      else reject(new Error(`git ${args[0]} failed in ${cwd}: ${stderr.trim()}`));
    });
  });
}

export async function isGitRepo(dir) {
  try {
    const out = await git(dir, ['rev-parse', '--git-dir']);
    return out.trim().length > 0;
  } catch {
    return false;
  }
}

export function cloneBare(url, dest) {
  return new Promise((resolve, reject) => {
    execFile('git', ['clone', '--bare', '--quiet', '--', url, dest], { env: ENV, maxBuffer: 1 << 26 }, (err, _o, stderr) => {
      if (err) reject(new Error(`Could not clone ${url}: ${(stderr || err.message).trim()}`));
      else resolve();
    });
  });
}
