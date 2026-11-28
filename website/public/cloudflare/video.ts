const videoCacheControl = 'public, max-age=0';

export default {
  async fetch(request, env): Promise<Response> {
    const asset = await env.ASSETS.fetch(request);
    if (
      asset.status !== 200 ||
      asset.headers.get('content-type') !== 'video/mp4'
    )
      return asset;

    const headers = new Headers(asset.headers);
    headers.set('Cache-Control', videoCacheControl);
    headers.set('Accept-Ranges', 'bytes');
    const fullResponse = () =>
      new Response(asset.body, { status: 200, headers });
    const range = request.headers.get('Range');
    if (request.method !== 'GET' || !range) return fullResponse();

    const ifRange = request.headers.get('If-Range');
    if (
      ifRange &&
      (ifRange.startsWith('W/') || ifRange !== headers.get('ETag'))
    )
      return fullResponse();

    const match = /^bytes=(\d*)-(\d*)$/i.exec(range.trim());
    if (!match || (!match[1] && !match[2])) return fullResponse();

    const video = await asset.blob();
    const size = video.size;
    const start = match[1]
      ? Number(match[1])
      : Math.max(0, size - Number(match[2]));
    const end =
      match[1] && match[2] ? Math.min(Number(match[2]), size - 1) : size - 1;
    if (start >= size || start > end) {
      headers.set('Content-Range', `bytes */${size}`);
      headers.set('Content-Length', '0');
      return new Response(null, { status: 416, headers });
    }

    headers.set('Content-Range', `bytes ${start}-${end}/${size}`);
    headers.set('Content-Length', String(end - start + 1));
    return new Response(video.slice(start, end + 1), { status: 206, headers });
  },
} satisfies ExportedHandler<VideoEnv>;
