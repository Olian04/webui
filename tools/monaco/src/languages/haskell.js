export const conf = {
  comments: { lineComment: '--', blockComment: ['{-', '-}'] },
  brackets: [['{', '}'], ['[', ']'], ['(', ')']],
  autoClosingPairs: [
    { open: '{', close: '}' },
    { open: '[', close: ']' },
    { open: '(', close: ')' },
    { open: '"', close: '"', notIn: ['string'] },
  ],
  surroundingPairs: [
    { open: '{', close: '}' },
    { open: '[', close: ']' },
    { open: '(', close: ')' },
    { open: '"', close: '"' },
  ],
};

export const language = {
  defaultToken: '',
  tokenPostfix: '.hs',
  keywords: ['case', 'class', 'data', 'default', 'deriving', 'do', 'else', 'forall', 'foreign', 'if', 'import', 'in', 'infix', 'infixl', 'infixr', 'instance', 'let', 'module', 'newtype', 'of', 'then', 'type', 'where', 'qualified', 'as', 'hiding', 'mdo', 'rec', 'proc'],
  escapes: /\\(?:[abfnrtv\\"'&]|\^[@-_]|x[0-9A-Fa-f]+|o[0-7]+|\d+|[A-Z]{2,3})/,
  tokenizer: {
    root: [
      [/\{-#/, 'keyword', '@pragma'],
      [/\{-/, 'comment', '@comment'],
      // a line comment is -- followed by something that is not a symbol (so --> is an operator)
      [/--+(?![!#$%&*+./<=>?@\\^|~:-]).*$/, 'comment'],
      [/--+$/, 'comment'],
      // a name that begins a signature: name ::
      [/^[a-z_][\w']*(?=\s*::)/, 'function'],
      [/\b(?:True|False)\b/, 'keyword'],
      [/[a-z_][\w']*/, { cases: { '@keywords': 'keyword', '@default': '' } }],
      // constructors, types and modules: Data.Map.Map
      [/[A-Z][\w']*(?:\.[A-Z][\w']*)*/, 'type'],
      [/0[xX][0-9A-Fa-f]+|0[oO][0-7]+|0[bB][01]+/, 'number'],
      [/\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/, 'number'],
      [/'(?:[^'\\]|@escapes)'/, 'string'],
      [/"/, 'string', '@string'],
      [/`[A-Za-z_][\w'.]*`/, 'keyword'],
      [/::|=>|->|<-|\\|\.\.|[=|@~]/, 'keyword'],
      [/[!#$%&*+./<>?^:-]+/, 'delimiter'],
      [/[{}()[\],;]/, 'delimiter.bracket'],
    ],
    comment: [
      [/\{-/, 'comment', '@push'],
      [/-\}/, 'comment', '@pop'],
      [/[^{-]+/, 'comment'],
      [/./, 'comment'],
    ],
    pragma: [
      [/#-\}/, 'keyword', '@pop'],
      [/[^#]+/, 'keyword'],
      [/#/, 'keyword'],
    ],
    string: [
      [/[^\\"]+/, 'string'],
      [/@escapes/, 'string.escape'],
      [/\\$/, 'string.escape'],
      [/\\\s/, 'string.escape'],
      [/\\./, 'string.escape.invalid'],
      [/"/, 'string', '@pop'],
    ],
  },
};
