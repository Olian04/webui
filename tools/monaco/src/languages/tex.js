export const conf = {
  comments: { lineComment: '%' },
  brackets: [['{', '}'], ['[', ']'], ['(', ')']],
  autoClosingPairs: [
    { open: '{', close: '}' },
    { open: '[', close: ']' },
    { open: '(', close: ')' },
    { open: '$', close: '$', notIn: ['comment'] },
  ],
  surroundingPairs: [
    { open: '{', close: '}' },
    { open: '[', close: ']' },
    { open: '(', close: ')' },
    { open: '$', close: '$' },
  ],
};

export const language = {
  defaultToken: '',
  tokenPostfix: '.tex',
  tokenizer: {
    root: [
      [/(?<!\\)%.*$/, 'comment'],
      // \begin{env} and \end{env}
      [/(\\(?:begin|end))(\{)([^}]*)(\})/, ['keyword', 'delimiter.bracket', 'type', 'delimiter.bracket']],
      [/\\(?:verb)\*?(\|)[^|]*\1/, 'string'],
      [/\$\$/, 'string', '@display'],
      [/\$/, 'string', '@math'],
      [/\\\[/, 'string', '@displayBracket'],
      [/\\\(/, 'string', '@mathParen'],
      [/\\[A-Za-z@]+\*?/, 'keyword'],
      [/\\[^A-Za-z]/, 'keyword'],
      [/[{}[\]]/, 'delimiter.bracket'],
      [/[&~]/, 'delimiter'],
      [/#\d/, 'variable'],
    ],
    math: [
      [/\\\$/, 'string'],
      [/\$/, 'string', '@pop'],
      { include: '@mathBody' },
    ],
    display: [
      [/\$\$/, 'string', '@pop'],
      { include: '@mathBody' },
    ],
    displayBracket: [
      [/\\\]/, 'string', '@pop'],
      { include: '@mathBody' },
    ],
    mathParen: [
      [/\\\)/, 'string', '@pop'],
      { include: '@mathBody' },
    ],
    mathBody: [
      [/(?<!\\)%.*$/, 'comment'],
      [/\\[A-Za-z@]+\*?/, 'keyword'],
      [/\\[^A-Za-z]/, 'keyword'],
      [/\d+(?:\.\d+)?/, 'number'],
      [/[{}[\]]/, 'delimiter.bracket'],
      [/[_^&=+\-*/<>|]/, 'delimiter'],
      [/[^\\$%\d{}[\]_^&=+\-*/<>|]+/, 'string'],
    ],
  },
};
