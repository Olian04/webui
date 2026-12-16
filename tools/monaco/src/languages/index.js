// The languages Monaco does not highlight, and that webui's applications show often enough that an
// editor in them should not be plain text. Each is a Monarch grammar of our own, loaded when an
// editor of that language is on the page, as Monaco's own are. The list is also what build.mjs
// writes into internal/langs/gen/monaco.json, so pkg/lang has a constant for each.
//
// A grammar highlights and does no more: it knows comments and brackets, and no folding or completion.
export const languages = [
  { id: 'toml', aliases: ['TOML', 'toml'], extensions: ['.toml'], load: () => import('./toml.js') },
  { id: 'diff', aliases: ['Diff', 'diff', 'patch'], extensions: ['.diff', '.patch'], load: () => import('./diff.js') },
  { id: 'makefile', aliases: ['Makefile', 'makefile', 'make'], extensions: ['.mk'], filenames: ['Makefile', 'makefile', 'GNUmakefile'], load: () => import('./makefile.js') },
  { id: 'nginx', aliases: ['Nginx', 'nginx'], extensions: ['.nginx'], filenames: ['nginx.conf'], load: () => import('./nginx.js') },
  { id: 'http', aliases: ['HTTP', 'http'], extensions: ['.http'], load: () => import('./http.js') },
  { id: 'tex', aliases: ['TeX', 'LaTeX', 'tex', 'latex'], extensions: ['.tex', '.sty', '.cls'], load: () => import('./tex.js') },
  { id: 'haskell', aliases: ['Haskell', 'haskell'], extensions: ['.hs'], load: () => import('./haskell.js') },
];
