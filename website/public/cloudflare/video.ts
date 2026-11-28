const videoCacheControl = 'public, max-age=0, s-maxage=86400';

export default {
  async fetch(request, env): Promise<Response> {
    const asset = await env.ASSETS.fetch(request);
    if (
      asset.status !== 200 ||
      asset.headers.get('content-type') !== 'video/mp4'
    )
      return asset;

    const response = new Response(asset.body, asset);
    response.headers.set('Cache-Control', videoCacheControl);
    return response;
  },
} satisfies ExportedHandler<VideoEnv>;
