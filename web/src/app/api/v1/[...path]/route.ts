import { NextRequest, NextResponse } from 'next/server';

const BACKEND = process.env.API_URL ?? 'http://localhost:8080';

async function proxy(req: NextRequest, params: Promise<{ path: string[] }>, method: string) {
  const { path } = await params;
  const url = `${BACKEND}/api/v1/${path.join('/')}${req.nextUrl.search}`;

  const headers: Record<string, string> = {
    'content-type': req.headers.get('content-type') ?? 'application/json',
  };
  const auth = req.headers.get('authorization');
  if (auth) headers['authorization'] = auth;

  const body = method !== 'GET' && method !== 'HEAD' ? await req.text() : undefined;

  console.log(`[proxy] ${method} /api/v1/${path.join('/')} auth=${auth ? 'yes' : 'no'}`);

  let res: Response;
  try {
    res = await fetch(url, { method, headers, body });
  } catch (err) {
    console.error(`[proxy] backend unreachable: ${url}`, err);
    return NextResponse.json({ error: 'backend unreachable', code: 'BACKEND_ERROR' }, { status: 502 });
  }

  if (res.status >= 400) {
    const errBody = await res.text();
    console.error(`[proxy] ${res.status} ${method} /api/v1/${path.join('/')} — ${errBody.slice(0, 200)}`);
    return new NextResponse(errBody, {
      status: res.status,
      headers: { 'content-type': res.headers.get('content-type') ?? 'application/json' },
    });
  }

  const text = await res.text();
  return new NextResponse(text, {
    status: res.status,
    headers: { 'content-type': res.headers.get('content-type') ?? 'application/json' },
  });
}

export async function GET(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  return proxy(req, params, 'GET');
}
export async function POST(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  return proxy(req, params, 'POST');
}
export async function PUT(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  return proxy(req, params, 'PUT');
}
export async function PATCH(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  return proxy(req, params, 'PATCH');
}
export async function DELETE(req: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  return proxy(req, params, 'DELETE');
}
