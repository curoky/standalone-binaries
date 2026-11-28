import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const binary = resolve(process.argv[2]);
const root = mkdtempSync(join(tmpdir(), 'nil-formatting-'));
const bin = join(root, 'bin');
mkdirSync(bin);
const defaultText = '{ x = 1; }\n';
const customText = '{ custom = true; }\n';
// Test command dispatch without bringing real nixfmt and GHC into the build graph.
for (const [name, text] of [['nixfmt', defaultText], ['custom-formatter', customText]]) {
  writeFileSync(join(bin, name), `#!${process.execPath}\nprocess.stdin.resume();
process.stdin.on('end', () => process.stdout.write(${JSON.stringify(text)}));\n`, { mode: 0o755 });
}

async function check(command, path, expected) {
  const child = spawn(binary, ['--stdio'], {
    cwd: root,
    env: { HOME: root, PATH: path },
    stdio: ['pipe', 'pipe', 'inherit'],
  });
  const timeout = setTimeout(() => {
    child.kill();
    throw new Error('nil formatting test timed out');
  }, 15000);
  let buffer = Buffer.alloc(0);
  let nextId = 1;
  const pending = new Map();
  function send(message) {
    const body = JSON.stringify({ jsonrpc: '2.0', ...message });
    child.stdin.write(`Content-Length: ${Buffer.byteLength(body)}\r\n\r\n${body}`);
  }
  function request(method, params) {
    const id = nextId++;
    return new Promise(resolve => {
      pending.set(id, resolve);
      send({ id, method, params });
    });
  }
  child.stdout.on('data', data => {
    buffer = Buffer.concat([buffer, data]);
    for (;;) {
      const end = buffer.indexOf('\r\n\r\n');
      if (end < 0) return;
      const length = Number(/Content-Length: (\d+)/i.exec(buffer.subarray(0, end).toString())[1]);
      if (buffer.length < end + 4 + length) return;
      const message = JSON.parse(buffer.subarray(end + 4, end + 4 + length).toString());
      buffer = buffer.subarray(end + 4 + length);
      if (message.method && message.id !== undefined) {
        send({ id: message.id, result: message.method === 'workspace/configuration' ? [{}] : null });
      } else {
        pending.get(message.id)?.(message);
        pending.delete(message.id);
      }
    }
  });
  try {
    const initialized = await request('initialize', {
      rootUri: pathToFileURL(root).href,
      capabilities: {},
      initializationOptions: command ? { formatting: { command } } : undefined,
    });
    assert(!initialized.error, JSON.stringify(initialized));
    send({ method: 'initialized', params: {} });
    const uri = pathToFileURL(join(root, 'default.nix')).href;
    send({ method: 'textDocument/didOpen', params: {
      textDocument: { uri, languageId: 'nix', version: 1, text: '{x=1;}\n' },
    } });
    const response = await request('textDocument/formatting', {
      textDocument: { uri }, options: { tabSize: 2, insertSpaces: true },
    });
    if (expected === null) {
      assert(response.error?.message.includes('Failed to run formatter ["nixfmt"]'), JSON.stringify(response));
      assert(!response.error.message.includes('/nix/store/'));
    } else {
      assert(!response.error, JSON.stringify(response));
      assert.equal(response.result?.[0]?.newText, expected);
    }
  } finally {
    clearTimeout(timeout);
    child.kill();
  }
}

try {
  await check(undefined, bin, defaultText);
  await check(['custom-formatter'], bin, customText);
  await check(undefined, root, null);
  console.log('nil formatter PATH lookup, override and missing-command checks passed');
} finally {
  rmSync(root, { recursive: true, force: true });
}
