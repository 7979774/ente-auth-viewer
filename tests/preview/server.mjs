// 画面の確認用。app/frontend/ を 127.0.0.1 だけに公開し、mock.js を差し込む。
import { createServer } from 'node:http';
import { readFile, readdir } from 'node:fs/promises';
import { inflateRawSync } from 'node:zlib';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const frontend = join(here, '..', '..', 'app', 'frontend');
const files = { '/': [frontend, 'index.html', 'text/html'], '/style.css': [frontend, 'style.css', 'text/css'], '/mock.js': [here, 'mock.js', 'text/javascript'] };
for (const name of await readdir(frontend)) if (name.endsWith('.js')) files['/' + name] = [frontend, name, 'text/javascript'];

// アプリと同じ icons.zip から絵を1つ取り出す
const zip = await readFile(join(here, '..', '..', 'app', 'backend', 'icons.zip'));
function icon(name) {
  const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 5, 6]));
  for (let at = zip.readUInt32LE(end + 16), n = zip.readUInt16LE(end + 10); n > 0; n--) {
    const [size, nameSize, extra, comment, start] = [zip.readUInt32LE(at + 20), zip.readUInt16LE(at + 28), zip.readUInt16LE(at + 30), zip.readUInt16LE(at + 32), zip.readUInt32LE(at + 42)];
    if (zip.toString('utf8', at + 46, at + 46 + nameSize) === name) {
      const data = start + 30 + zip.readUInt16LE(start + 26) + zip.readUInt16LE(start + 28);
      return inflateRawSync(zip.subarray(data, data + size));
    }
    at += 46 + nameSize + extra + comment;
  }
  return null;
}

createServer(async (req, res) => {
  const path = decodeURI(new URL(req.url, 'http://x').pathname);
  const svg = path.startsWith('/icons/') && icon(path.slice(7));
  if (svg) { res.writeHead(200, { 'content-type': 'image/svg+xml', 'cache-control': 'max-age=86400' }).end(svg); return; }
  if (path === '/logo.png') { res.writeHead(200, { 'content-type': 'image/png' }).end(await readFile(join(frontend, 'logo.png'))); return; }
  const found = files[path];
  if (!found) { res.writeHead(404).end(); return; }
  try {
    let body = await readFile(join(found[0], found[1]), 'utf8');
    if (found[1] === 'index.html') body = body.replace('<script type="module"', '<script src="mock.js"></script><script type="module"');
    res.writeHead(200, { 'content-type': found[2] + '; charset=utf-8', 'cache-control': 'no-store' }).end(body);
  } catch (error) {
    res.writeHead(500).end(String(error));
  }
}).listen(4179, '127.0.0.1');
