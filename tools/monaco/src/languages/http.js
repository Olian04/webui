// An HTTP message as it is written in a file or a document: a request line or a status line, headers,
// and a body that is left as it is.
export const conf = {
  comments: { lineComment: '#' },
};

export const language = {
  defaultToken: '',
  tokenPostfix: '.http',
  methods: ['GET', 'HEAD', 'POST', 'PUT', 'DELETE', 'CONNECT', 'OPTIONS', 'TRACE', 'PATCH'],
  tokenizer: {
    // between messages: a comment, a blank line, or the line that begins one
    root: [
      [/^#.*$/, 'comment'],
      [/^HTTP(?=\/\d)/, 'keyword', '@status'],
      [/^[A-Z]+(?=\s+\S)/, { cases: { '@methods': { token: 'keyword', next: '@request' }, '@default': '' } }],
      [/.+/, ''],
      [/\s+/, ''],
    ],
    // POST /path HTTP/1.1
    request: [
      { include: '@leave' },
      [/\s+/, ''],
      [/HTTP(?=\/\d)/, 'keyword'],
      [/(?<=HTTP)\/\d(?:\.\d)?/, 'number'],
      [/\S+/, 'string'],
    ],
    // HTTP/1.1 200 OK
    status: [
      { include: '@leave' },
      [/(?<=HTTP)\/\d(?:\.\d)?/, 'number'],
      [/\s+\d{3}\b/, 'number'],
      [/.+/, 'string'],
    ],
    // the next line after a request line or a status line is a header, or the blank line before the body (a line is read
    // alone, and a state that is left at the end of a line cannot be: nothing is matched there)
    leave: [
      [/^[A-Za-z][A-Za-z0-9-]*(?=:)/, { token: 'attribute.name', switchTo: '@headers' }],
      [/^\s*$/, { token: '', switchTo: '@body' }],
    ],
    // a header is Name: value, until the blank line
    headers: [
      [/^[A-Za-z][A-Za-z0-9-]*(?=:)/, 'attribute.name'],
      [/:/, 'delimiter'],
      [/[^:]+$/, 'string'],
      [/^\s*$/, { token: '', switchTo: '@body' }],
    ],
    // a body runs to the line that ends the message (### in a .http file), and is not read
    body: [
      [/^###.*$/, 'comment', '@popall'],
      [/.+/, ''],
    ],
  },
};
