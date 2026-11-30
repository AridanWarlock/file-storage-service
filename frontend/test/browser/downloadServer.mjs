import { createServer } from 'node:http'

createServer((request, response) => {
  const match = /^\/api\/v1\/files\/(\d+)\/download$/.exec(request.url)
  if (request.method !== 'GET' || !match) {
    response.writeHead(404).end()
    return
  }
  const [, id] = match
  response.writeHead(200, {
    'Content-Type': 'application/octet-stream',
    'Content-Disposition': `attachment; filename="original-${id}.txt"`,
  }).end(`file ${id}`)
}).listen(4174, '127.0.0.1')
