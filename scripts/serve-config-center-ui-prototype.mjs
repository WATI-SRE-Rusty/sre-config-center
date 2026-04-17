import fs from 'node:fs';
import http from 'node:http';
import path from 'node:path';

const ROOT = path.resolve('docs/prototypes/config-center-ui');
const MIME_TYPES = new Map([
  ['.css', 'text/css; charset=utf-8'],
  ['.html', 'text/html; charset=utf-8'],
  ['.js', 'text/javascript; charset=utf-8'],
  ['.json', 'application/json; charset=utf-8'],
  ['.map', 'application/json; charset=utf-8'],
  ['.svg', 'image/svg+xml; charset=utf-8']
]);

function parseArgs(argv) {
  const args = {
    host: '127.0.0.1',
    port: 4173
  };

  for (let index = 0; index < argv.length; index += 1) {
    const value = argv[index];

    if (value === '--host') {
      args.host = argv[++index];
    } else if (value.startsWith('--host=')) {
      args.host = value.slice('--host='.length);
    } else if (value === '--port') {
      args.port = Number(argv[++index]);
    } else if (value.startsWith('--port=')) {
      args.port = Number(value.slice('--port='.length));
    } else if (value === '--root') {
      args.root = argv[++index];
    } else if (value.startsWith('--root=')) {
      args.root = value.slice('--root='.length);
    } else if (value === '--help' || value === '-h') {
      args.help = true;
    }
  }

  return args;
}

function printHelp() {
  process.stdout.write(
    [
      'Usage: node scripts/serve-config-center-ui-prototype.mjs [options]',
      '',
      'Options:',
      '  --host <host>   Host to bind to (default: 127.0.0.1)',
      '  --port <port>   Port to bind to (default: 4173)',
      '  --root <path>   Prototype root directory (default: docs/prototypes/config-center-ui)'
    ].join('\n') + '\n'
  );
}

function contentTypeFor(filePath) {
  return MIME_TYPES.get(path.extname(filePath).toLowerCase()) ?? 'application/octet-stream';
}

function safeDecodePath(requestPath) {
  try {
    return decodeURIComponent(requestPath);
  } catch {
    return null;
  }
}

function safeJoin(root, requestPath) {
  const decodedPath = safeDecodePath(requestPath);
  if (decodedPath === null) {
    return null;
  }

  const pathSegments = decodedPath.split(/[\\/]+/).filter(Boolean);
  if (pathSegments.includes('..')) {
    return null;
  }

  const normalizedPath = path.normalize(decodedPath).replace(/^(\.\.[/\\])+/, '');
  const resolvedPath = path.resolve(root, `.${normalizedPath}`);

  if (!resolvedPath.startsWith(root + path.sep) && resolvedPath !== root) {
    return null;
  }

  return resolvedPath;
}

function serveFile(response, filePath) {
  try {
    const stream = fs.createReadStream(filePath);
    response.writeHead(200, { 'content-type': contentTypeFor(filePath) });
    stream.on('error', () => {
      if (!response.headersSent) {
        response.writeHead(500, { 'content-type': 'text/plain; charset=utf-8' });
      }
      response.end('Internal Server Error');
    });
    stream.pipe(response);
  } catch (error) {
    response.writeHead(500, { 'content-type': 'text/plain; charset=utf-8' });
    response.end(error.message);
  }
}

function startServer({ host, port, root }) {
  const server = http.createServer((request, response) => {
    const rawPath = request.url?.split('?')[0]?.split('#')[0] ?? '/';
    const relativePath = rawPath === '/' ? '/index.html' : rawPath;
    const filePath = safeJoin(root, relativePath);

    if (!filePath) {
      response.writeHead(400, { 'content-type': 'text/plain; charset=utf-8' });
      response.end('Bad Request');
      return;
    }

    if (!fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) {
      response.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' });
      response.end('Not Found');
      return;
    }

    serveFile(response, filePath);
  });

  server.listen(port, host, () => {
    const address = server.address();
    const actualPort = typeof address === 'object' && address ? address.port : port;
    process.stdout.write(`Serving ${root} at http://${host}:${actualPort}/\n`);
  });

  const close = () => {
    server.close(() => process.exit(0));
  };

  process.on('SIGINT', close);
  process.on('SIGTERM', close);
}

const args = parseArgs(process.argv.slice(2));

if (args.help) {
  printHelp();
} else {
  const root = path.resolve(args.root ?? ROOT);
  if (!fs.existsSync(root) || !fs.statSync(root).isDirectory()) {
    throw new Error(`Prototype root does not exist: ${root}`);
  }

  startServer({
    host: args.host,
    port: Number.isFinite(args.port) ? args.port : 4173,
    root
  });
}
