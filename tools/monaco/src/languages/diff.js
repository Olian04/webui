// A unified diff. The colours are the ones the server gives a diff fence in Markdown: an added line is
// green (number), a removed line red (string), a hunk header the keyword colour, a file header a comment.
export const conf = {};

export const language = {
  defaultToken: '',
  tokenPostfix: '.diff',
  tokenizer: {
    root: [
      [/^(?:diff |index |new file mode|deleted file mode|old mode|new mode|similarity index|rename (?:from|to)|Binary files).*$/, 'comment'],
      [/^(?:---|\+\+\+)(?:\s.*)?$/, 'comment'],
      [/^@@.*$/, 'keyword'],
      [/^\+.*$/, 'number'],
      [/^-.*$/, 'string'],
      [/^\\.*$/, 'comment'],
      [/^.*$/, ''],
    ],
  },
};
