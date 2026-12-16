export const conf = {
  comments: { lineComment: '#' },
  brackets: [['{', '}'], ['(', ')']],
  autoClosingPairs: [
    { open: '{', close: '}' },
    { open: '(', close: ')' },
    { open: '"', close: '"', notIn: ['string'] },
    { open: "'", close: "'", notIn: ['string'] },
  ],
  surroundingPairs: [
    { open: '{', close: '}' },
    { open: '(', close: ')' },
    { open: '"', close: '"' },
    { open: "'", close: "'" },
  ],
};

export const language = {
  defaultToken: '',
  tokenPostfix: '.makefile',
  directives: ['include', '-include', 'sinclude', 'ifeq', 'ifneq', 'ifdef', 'ifndef', 'else', 'endif', 'define', 'endef', 'export', 'unexport', 'override', 'private', 'vpath', 'undefine'],
  functions: ['subst', 'patsubst', 'strip', 'findstring', 'filter', 'filter-out', 'sort', 'word', 'wordlist', 'words', 'firstword', 'lastword', 'dir', 'notdir', 'suffix', 'basename', 'addsuffix', 'addprefix', 'join', 'wildcard', 'realpath', 'abspath', 'if', 'or', 'and', 'foreach', 'call', 'value', 'eval', 'origin', 'flavor', 'shell', 'error', 'warning', 'info', 'file'],
  tokenizer: {
    root: [
      [/^\t/, '', '@recipe'],
      [/#.*$/, 'comment'],
      [/^\.[A-Z_]+(?=\s*:)/, 'keyword'],
      [/^(?:-?include|sinclude|ifeq|ifneq|ifdef|ifndef|else|endif|define|endef|export|unexport|override|private|vpath|undefine)\b/, 'keyword'],
      // variable assignment
      [/^[A-Za-z0-9_.%-]+(?=\s*(?:[:+?!]|::)?=)/, 'variable'],
      [/(?:::|[:+?!])?=/, 'delimiter'],
      // a rule: targets before the colon
      [/^[^\s:=#$][^:=#$]*(?=:(?!=))/, 'type'],
      [/:(?!=)/, 'delimiter'],
      { include: '@common' },
    ],
    recipe: [
      [/\\$/, 'delimiter'],
      [/$/, '', '@pop'],
      [/^[-@+]+/, 'keyword'],
      [/#.*$/, ''],
      { include: '@common' },
      [/[^$"'\\\s]+/, ''],
      [/\s+/, ''],
      [/\\./, ''],
    ],
    common: [
      [/\$[@<^?*%+|]/, 'variable'],
      [/\$[A-Za-z0-9_]/, 'variable'],
      [/\$\(\s*([a-z-]+)(?=\s)/, { cases: { '$1@functions': 'keyword', '@default': 'variable' } }, ],
      [/\$[({]/, 'variable', '@reference'],
      [/"([^"\\]|\\.)*"/, 'string'],
      [/'[^']*'/, 'string'],
      [/\d+/, 'number'],
      [/\s+/, ''],
    ],
    reference: [
      [/[)}]/, 'variable', '@pop'],
      [/\$[({]/, 'variable', '@reference'],
      [/[^)}$]+/, 'variable'],
      [/\$/, 'variable'],
    ],
  },
};
