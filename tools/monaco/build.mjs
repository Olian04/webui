// Builds the Monaco editor assets that webui embeds, from the pinned monaco-editor
// package. Run it with `make monaco`. Its output is committed, because the module is
// built by `go get` and there is no step for this on the other side.
//
// What it makes:
//
//   pkg/codeeditor/editor/            the editor: one ES module (our glue and Monaco
//                                     together), its lazily loaded chunks (one for each
//                                     language's highlighting), the stylesheet, the icon
//                                     font and the plain editor worker.
//   pkg/codeeditor/<service>/worker/  the worker of each language service, one package for
//                                     each, so an application that does not import it does
//                                     not carry it.
//   internal/langs/gen/monaco.json    the languages Monaco highlights and what they are called, which `make generate` joins with chroma's into pkg/lang.
import * as esbuild from 'esbuild';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, '../..');
const monacoDir = path.join(here, 'node_modules/monaco-editor');
const version = JSON.parse(fs.readFileSync(path.join(monacoDir, 'package.json'), 'utf8')).version;

const coreOut = path.join(root, 'pkg/codeeditor/editor');
const services = { json: 'json', css: 'css', html: 'html', typescript: 'ts' };

const common = {
  bundle: true,
  minify: true,
  legalComments: 'none',
  logLevel: 'warning',
  loader: { '.ttf': 'file' },
  assetNames: 'assets/[name]-[hash]',
};

fs.rmSync(coreOut, { recursive: true, force: true });
fs.mkdirSync(coreOut, { recursive: true });

// ------------------------------------------------------------------------- core
const core = await esbuild.build({
  ...common,
  entryPoints: { code: path.join(here, 'src/code.js') },
  outdir: coreOut,
  format: 'esm',
  splitting: true,
  chunkNames: 'chunks/[name]-[hash]',
  entryNames: '[name]-[hash]',
  metafile: true,
});

// Each lazily loaded chunk that imports the editor's styles gets its own copy of them,
// and none is ever linked: the page links the one beside the entry.
for (const file of fs.readdirSync(path.join(coreOut, 'chunks'))) {
  if (file.endsWith('.css')) fs.rmSync(path.join(coreOut, 'chunks', file));
}

const worker = async (name, entry, outdir) => {
  const result = await esbuild.build({
    ...common,
    entryPoints: { [name]: entry },
    outdir,
    format: 'iife',
    entryNames: '[name]-[hash]',
    metafile: true,
  });
  return Object.keys(result.metafile.outputs)[0];
};

const editorWorker = await worker('editor.worker', 'monaco-editor/editor/editor.worker.js', path.join(coreOut, 'workers'));

const outputs = Object.keys(core.metafile.outputs).map((o) => path.relative(coreOut, path.resolve(here, o)));
const entry = outputs.find((o) => /^code-[A-Z0-9]+\.js$/.test(o));
const style = outputs.find((o) => /^code-[A-Z0-9]+\.css$/.test(o));
if (!entry || !style) throw new Error(`no entry or stylesheet in ${outputs.join(', ')}`);

// What a page can ask for as it begins, so that the browser does not find it only as it reads the entry: the files that the entry imports, and those that they import
// (a chunk is found by reading the one before it, six deep in the worst case, one round trip for each), and the icon font that the stylesheet names, which
// waits for the stylesheet too. Only what is imported statically: a language's mode is a dynamic import and is loaded when a language is on the page.
const rel = (o) => path.relative(coreOut, path.resolve(here, o));
const entryKey = Object.keys(core.metafile.outputs).find((o) => rel(o) === entry);
const preload = [];
(function walk(key) {
  for (const imp of core.metafile.outputs[key].imports) {
    if (imp.kind !== 'import-statement' || !core.metafile.outputs[imp.path]) continue;
    const file = rel(imp.path);
    if (!preload.includes(file)) {
      preload.push(file);
      walk(imp.path);
    }
  }
})(entryKey);
const fonts = outputs.filter((o) => /\.ttf$/.test(o));

fs.writeFileSync(
  path.join(coreOut, 'manifest.json'),
  JSON.stringify({ version, entry, style, editorWorker: path.relative(coreOut, path.resolve(here, editorWorker)), preload, fonts }, null, 2) + '\n',
);
fs.copyFileSync(path.join(monacoDir, 'LICENSE'), path.join(coreOut, 'LICENSE-monaco.txt'));
fs.copyFileSync(path.join(monacoDir, 'ThirdPartyNotices.txt'), path.join(coreOut, 'THIRD-PARTY-NOTICES-monaco.txt'));

// -------------------------------------------------------------- language services
const entries = {
  json: 'monaco-editor/language/json/json.worker.js',
  css: 'monaco-editor/language/css/css.worker.js',
  html: 'monaco-editor/language/html/html.worker.js',
  typescript: 'monaco-editor/language/typescript/ts.worker.js',
};
for (const [pkg, id] of Object.entries(services)) {
  const dir = path.join(root, 'pkg/codeeditor', pkg, 'worker');
  fs.rmSync(dir, { recursive: true, force: true });
  fs.mkdirSync(dir, { recursive: true });
  await worker(`${id}.worker`, entries[pkg], dir);
}

// --------------------------------------------------------------------- languages
// Monaco highlights what its definitions register, and the json feature registers json. What it is called, and by what else, is written for internal/langs/gen, which joins it
// with chroma's and writes pkg/lang. A definition is an object literal with a loader that is not run: the loader is left out and the rest is read. Ours are added to them.
const definitions = path.join(monacoDir, 'esm/vs/languages/definitions');
const found = new Map([
  ['plaintext', { id: 'plaintext', aliases: ['Plain Text', 'text'] }],
  ['json', { id: 'json', aliases: ['JSON', 'json'] }],
]);
for (const dir of fs.readdirSync(definitions).sort()) {
  const file = path.join(definitions, dir, 'register.js');
  if (!fs.existsSync(file)) continue;
  for (const m of fs.readFileSync(file, 'utf8').matchAll(/registerLanguage\(\s*(\{[\s\S]*?\n\})\s*\)/g)) {
    const l = new Function('return (' + m[1].replace(/loader:\s*\(\)\s*=>\s*import\([^)]*\)/g, 'loader: null') + ')')();
    if (/^[a-z0-9-]+$/.test(l.id)) found.set(l.id, { id: l.id, aliases: l.aliases ?? [] }); // freemarker also registers dotted variants of itself
  }
}
// The grammars of our own (src/languages) are for the languages that Monaco does not register; one that it does is left to it, and is an error here, so that ours is
// dropped on purpose and not shadowed.
const { languages: ours } = await import(path.join(here, 'src/languages/index.js'));
for (const l of ours) {
  if (found.has(l.id)) throw new Error(`src/languages/${l.id}.js: monaco ${version} registers ${l.id} itself; remove ours`);
  found.set(l.id, { id: l.id, aliases: l.aliases });
}
const languages = [...found.values()].sort((a, b) => a.id.localeCompare(b.id));
fs.writeFileSync(path.join(root, 'internal/langs/gen/monaco.json'), JSON.stringify({ version, languages }, null, 1) + '\n');
console.log(`monaco ${version}: ${entry}, ${languages.length} languages (run make generate for pkg/lang)`);
