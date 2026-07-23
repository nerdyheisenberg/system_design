# Chapter 15: Design Video Streaming (YouTube / Netflix)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ Upload videos (any format, up to 5GB)
  ✅ Watch videos with adaptive quality (240p → 4K)
  ✅ Search & discover videos
  ✅ Like, comment, subscribe

  NON-FUNCTIONAL:
  ✅ 1B DAU, 5 videos watched/day
  ✅ Upload volume: 500 hours of video per MINUTE (YouTube real number)
  ✅ Playback start < 2 seconds
  ✅ Global delivery via CDN
  ✅ 99.99% availability
```

## STEP 2: Estimation

```
  Video views: 1B × 5 = 5B/day → 58K QPS (peak: ~150K)
  Upload: 500 hrs/min × 60 min = 30,000 hours/day
  Storage: Average video 10min at 1080p ≈ 1.5GB raw → 300MB transcoded
  Daily: 30,000 hrs × 6 × 300MB = ~5.4 PB/day (all resolutions)
  5 years: ~10 EB (Exabytes) — this is why YouTube/Netflix build custom storage
```

## STEP 3: Upload Pipeline (The Hard Part)

```
  ┌──────────────────────────────────────────────────────────────────────┐
  │                   VIDEO UPLOAD PIPELINE                               │
  │                                                                       │
  │  ┌────────┐    ┌───────────┐    ┌────────────────────────────────┐  │
  │  │ Client │───▶│ Upload    │───▶│ Object Storage (S3)            │  │
  │  │        │    │ Service   │    │ Raw video stored here          │  │
  │  │ Resume-│    │ (presigned│    └──────────┬─────────────────────┘  │
  │  │ able   │    │  URL)     │               │                        │
  │  │ upload │    └───────────┘               │ Event: "video uploaded"│
  │  └────────┘                                ▼                        │
  │                                     ┌──────────────┐               │
  │                                     │   Kafka      │               │
  │                                     └──────┬───────┘               │
  │                                            │                       │
  │                    ┌───────────────────────┼───────────────────┐   │
  │                    │                       │                   │   │
  │             ┌──────▼──────┐    ┌──────────▼────────┐   ┌─────▼──┐│
  │             │ Transcoding │    │ Thumbnail         │   │ Meta- ││
  │             │ DAG         │    │ Generator         │   │ data  ││
  │             │             │    │ (extract frames,  │   │ Extract││
  │             │ 240p,360p,  │    │  ML best frame)   │   │        ││
  │             │ 480p,720p,  │    └───────────────────┘   └────────┘│
  │             │ 1080p,4K    │                                       │
  │             └──────┬──────┘                                       │
  │                    │                                               │
  │             ┌──────▼──────┐                                       │
  │             │ CDN Upload  │  Push transcoded chunks to edge      │
  │             │ (CloudFront │  locations worldwide                  │
  │             │  / Akamai)  │                                       │
  │             └─────────────┘                                       │
  └──────────────────────────────────────────────────────────────────────┘

  TRANSCODING DAG (Directed Acyclic Graph):
  Raw Video → Split into segments (10-second chunks)
           → Each chunk transcoded in parallel:
              ├── 240p + AAC audio
              ├── 360p + AAC audio
              ├── 480p + AAC audio
              ├── 720p + AAC audio
              ├── 1080p + AAC audio
              └── 4K + AAC audio
           → Generate manifest file (DASH/HLS)
           → Upload all to CDN

  Why DAG? Each step depends on previous. Parallel where possible.
  Tools: FFmpeg for transcoding, AWS Elastic Transcoder, or custom pipeline.
```

## STEP 4: Streaming — Adaptive Bitrate (ABR)

```
  HOW NETFLIX/YOUTUBE STREAMS:
  ┌──────────────────────────────────────────────────────────────────┐
  │  1. Client requests manifest file (.m3u8 for HLS / .mpd DASH) │
  │  2. Manifest lists ALL available quality levels + segment URLs │
  │  3. Client measures bandwidth → picks appropriate quality      │
  │  4. Downloads video in 2-10 second CHUNKS (not entire file!)  │
  │  5. Bandwidth drops? → switches to lower quality SEAMLESSLY   │
  │  6. Bandwidth improves? → switches to higher quality           │
  │                                                                   │
  │  Good WiFi:  ████ 1080p ████ 1080p ████ 4K ████ 4K            │
  │  Degrading:  ████ 1080p ████ 720p ████ 480p ████ 480p         │
  │  Recovering: ████ 480p  ████ 720p ████ 1080p ████ 1080p       │
  │                                                                   │
  │  Protocols:                                                      │
  │  ├── HLS (HTTP Live Streaming): Apple's protocol, most common  │
  │  ├── DASH (Dynamic Adaptive): Open standard, used by YouTube  │
  │  └── Both work over standard HTTP/HTTPS (CDN-friendly!)       │
  └──────────────────────────────────────────────────────────────────┘

  CDN ARCHITECTURE FOR VIDEO:
  ├── Origin: S3 with all transcoded segments
  ├── Edge: 200+ CloudFront PoPs worldwide cache popular videos
  ├── Cache hit rate: 90%+ for popular content (served from edge)
  ├── Long-tail content: Fetched from origin on first request, cached
  └── Pre-warming: Push trending/new releases to edges proactively
```

## STEP 5: Key Components

```
  SEARCH & DISCOVERY:
  ├── Elasticsearch: Full-text search on title, description, tags
  ├── ML Recommendation: Collaborative filtering + content-based
  ├── Trending: Real-time aggregation of views (Kafka → Flink → Redis)
  └── Personalized home feed: User watch history → ML ranking

  LIVE STREAMING (Extension):
  ├── RTMP ingest from broadcaster → transcoding servers
  ├── Segment into 1-2 second chunks (lower latency than VOD)
  ├── Push to CDN edge via HLS/DASH
  ├── Latency: 5-30 seconds (HLS) or 1-3 seconds (WebRTC/LL-HLS)
  └── Chat: Separate WebSocket service alongside video

  COST OPTIMIZATION:
  ├── Popular videos (top 20%): Keep ALL resolutions on CDN
  ├── Rare videos: Keep 480p + 720p only, transcode others on-demand
  ├── Old videos (> 1 year, < 10 views/month): Move to S3 Glacier
  └── CDN costs dominate: $0.085/GB × petabytes = millions/month
```

---

**Next Chapter**: [Chapter 16: Design a Distributed KV Store →](chapter_16_design_kv_store.md)
