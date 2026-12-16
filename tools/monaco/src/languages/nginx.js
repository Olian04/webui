export const conf = {
  comments: { lineComment: '#' },
  brackets: [['{', '}']],
  autoClosingPairs: [
    { open: '{', close: '}' },
    { open: '"', close: '"', notIn: ['string'] },
    { open: "'", close: "'", notIn: ['string'] },
  ],
  surroundingPairs: [
    { open: '{', close: '}' },
    { open: '"', close: '"' },
    { open: "'", close: "'" },
  ],
};

export const language = {
  defaultToken: '',
  tokenPostfix: '.nginx',
  // the blocks, which name a context and not an instruction
  blocks: ['http', 'server', 'location', 'upstream', 'events', 'stream', 'mail', 'types', 'map', 'geo', 'split_clients', 'limit_except', 'if', 'match', 'charset_map'],
  tokenizer: {
    root: [
      [/#.*$/, 'comment'],
      [/[{}]/, 'delimiter.bracket'],
      [/;/, 'delimiter'],
      [/"/, 'string', '@dq'],
      [/'/, 'string', '@sq'],
      [/\$\{?[A-Za-z_][A-Za-z0-9_]*\}?/, 'variable'],
      [/\b\d+(?:\.\d+)?(?:[kKmMgGsSdDhHwWyY]|ms|MB?|KB?|GB?)?\b/, 'number'],
      [/~\*?(?=\s)/, 'keyword'],
      // the first word of a statement is its directive
      [/^\s*[A-Za-z_][A-Za-z0-9_]*/, { cases: { '@blocks': 'type', '@default': 'keyword' } }],
      [/\b(?:on|off)\b/, 'keyword'],
      [/[^\s;{}"'$#]+/, ''],
      [/\s+/, ''],
    ],
    dq: [
      [/\$\{?[A-Za-z_][A-Za-z0-9_]*\}?/, 'variable'],
      [/[^"\\$]+/, 'string'],
      [/\\./, 'string.escape'],
      [/\$/, 'string'],
      [/"/, 'string', '@pop'],
    ],
    sq: [
      [/\$\{?[A-Za-z_][A-Za-z0-9_]*\}?/, 'variable'],
      [/[^'\\$]+/, 'string'],
      [/\\./, 'string.escape'],
      [/\$/, 'string'],
      [/'/, 'string', '@pop'],
    ],
  },
};
