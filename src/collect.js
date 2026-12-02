// Reads raw facts out of one repository. Nothing here leaves the machine.
import { git, gitLines } from './git.js';
import { resolveRenamedPath } from './text.js';

const RS = '\x1e';
const US = '\x1f';

function refArgs(branches) {
  return branches && branches.length ? branches : ['--branches', '--remotes', '--tags', 'HEAD'];
}

/**
 * @returns {Promise<{commits: object[], priorIdentities: {name:string,email:string}[], branches: object[], tags: string[]}>}
 */
export async function collectRepo(dir, { year, branches }) {
  const start = `${year}-01-01T00:00:00`;
  // Committer date may lag author date (rebases, cherry-picks) — scan wider, filter by author date later.
  const since = `${year - 1}-12-01T00:00:00`;
  const until = `${year + 1}-03-01T00:00:00`;
  const refs = refArgs(branches);

  const commits = [];
  let cur = null;
  await gitLines(
    dir,
    ['log', ...refs, `--since=${since}`, `--until=${until}`, '--date-order', '-M', '--numstat',
      `--format=${RS}%H${US}%P${US}%aN${US}%aE${US}%aI${US}%s`, '--'],
    (line) => {
      if (line.startsWith(RS)) {
        const [hash, parents, name, email, date, subject] = line.slice(1).split(US);
        cur = { hash, parents: parents ? parents.split(' ').length : 0, name, email, date, subject: subject || '', files: [] };
        if (date && date.slice(0, 4) === String(year)) commits.push(cur);
        return;
      }
      if (!cur || !line) return;
      const t1 = line.indexOf('\t');
      const t2 = line.indexOf('\t', t1 + 1);
      if (t1 < 0 || t2 < 0) return;
      const a = line.slice(0, t1);
      const d = line.slice(t1 + 1, t2);
      const binary = a === '-' || d === '-';
      cur.files.push({
        path: resolveRenamedPath(line.slice(t2 + 1)),
        added: binary ? 0 : Number(a) || 0,
        deleted: binary ? 0 : Number(d) || 0,
        binary,
      });
    },
  );

  const priorIdentities = [];
  const priorRaw = await git(dir, ['log', ...refs, `--before=${start}`, `--format=%aN${US}%aE`, '--']).catch(() => '');
  const seen = new Set();
  for (const l of priorRaw.split('\n')) {
    if (!l || seen.has(l)) continue;
    seen.add(l);
    const [name, email] = l.split(US);
    priorIdentities.push({ name, email });
  }

  const refsRaw = await git(dir, ['for-each-ref', `--format=%(refname)${US}%(committerdate:iso-strict)`, 'refs/heads', 'refs/remotes']).catch(() => '');
  const branchMap = new Map();
  for (const l of refsRaw.split('\n')) {
    if (!l) continue;
    const [ref, date] = l.split(US);
    let name;
    if (ref.startsWith('refs/heads/')) name = ref.slice(11);
    else if (ref.startsWith('refs/remotes/')) name = ref.slice(13).split('/').slice(1).join('/');
    if (!name || name === 'HEAD') continue;
    const prev = branchMap.get(name);
    if (!prev || prev < date) branchMap.set(name, date);
  }
  const branchList = [...branchMap].map(([name, lastCommit]) => ({ name, lastCommit }));

  const tagsRaw = await git(dir, ['for-each-ref', '--format=%(creatordate:iso-strict)', 'refs/tags']).catch(() => '');
  const tags = tagsRaw.split('\n').filter((d) => d.slice(0, 4) === String(year));

  return { commits, priorIdentities, branches: branchList, tags };
}
