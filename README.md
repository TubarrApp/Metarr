# Metarr

Metarr is a Go-based command line tool for pairing video files with their JSON/NFO metadata, enriching the metadata, and optionally transcoding/renaming the underlying media. It automates the workflow of preparing large video libraries for media servers (e.g. Plex, Jellyfin, Emby) by combining metadata normalization, FFmpeg/FFprobe driven transforms, and a rich set of batch-friendly file operations.

## Highlights

- **Batch-oriented pairing** – match individual files or entire directories of videos/metadata via `--batch-pairs`, `--video-directory`, `--meta-directory`, or explicit file lists.
- **Metadata enrichment** – normalize or infer titles/descriptions, copy/paste fields, insert date tags, and rewrite values using `--meta-ops`.
- **Filename automation** – add prefixes/suffixes, enforce date tags, and repair names with `--filename-ops` or the built-in rename styles.
- **Smart transcoding** – drive FFmpeg with per-codec remap rules, GPU acceleration (`--transcode-gpu`, `--transcode-gpu-node`), CRF quality, filters, and thumbnail embedding/removal.
- **Deterministic filtering** – constrain work by file extension, prefix/suffix/contains rules, or skip videos entirely (`--skip-videos`) to do metadata-only edits.
- **Resource aware** – honor concurrency, CPU, and minimum free RAM thresholds before spinning up workers.
- **Observability** – structured logging to `~/.metarr/metarr.log`, optional profiling output, and log forwarding to a running Tubarr instance.

## Requirements

- FFmpeg and FFprobe available on your `PATH`
- (Optional) GPU drivers/device nodes when using hardware acceleration

## Install

```bash
git clone https://github.com/TubarrApp/Metarr.git
cd Metarr
go build -o metarr ./cmd/metarr
sudo mv metarr /usr/local/bin/metarr
metarr --help
```

The binary keeps its runtime artifacts under `~/.metarr/`:

- `metarr.log` – rolling program log
- `benchmark/` – created when `--benchmark` is enabled

## Quick Start

```bash
metarr \
  --video-directory /srv/media/videos \
  --meta-directory  /srv/media/meta \
  --output-ext mp4 \
  --transcode-video-codecs h265 \
  --transcode-audio-codecs aac \
  --filename-ops "date-tag:prefix:ymd" \
  --concurrency 4
```

For explicit source pairs (video and metadata file pair):

```bash
metarr --batch-pairs "/videos/show:/metadata/show"
```

Pass `--skip-videos` to only touch metadata/filenames.

## Configuration Sources

1. **Flags** – every option is exposed as a Cobra/Viper flag.
2. **Config file** – point to JSON/YAML/TOML/etc. via `--config-file path/to/config.yaml`. Keys match the flag names.

Example YAML config:

```yaml
video-directory:
  - /srv/media/videos
meta-directory:
  - /srv/media/meta
output-ext: mp4
rename-style: underscores
transcode-gpu: vaapi
transcode-gpu-node: /dev/dri/renderD128
transcode-video-codecs:
  - av1:h265
transcode-video-args:
  - "hevc:-crf 24 -preset slow"
transcode-audio-codecs:
  - flac:aac
transcode-audio-args:
  - "aac:-b:a 160k -ac 2"
meta-ops:
  - "title:prefix:[Archive] "
  - "description:suffix: (archived)"
filename-ops:
  - "prefix:[ARCHIVE] "
  - date-tag:suffix:ymd
purge-metafile: json
debug: 2
```

Quote values with leading or trailing spaces, since YAML trims them otherwise.

## Inputs, Filtering, and Safety Nets

- `--video-directory`, `--video-file`, `--meta-directory`, `--meta-file` – sources that can be mixed and matched. Only the top level of each directory is read (subdirectories are not searched). Video and metadata sources pair up in the order given. A video directory or file left without one is processed on its own: its existing tags are kept, meta and filtered operations don't apply, filename operations using template tags leave the name as it is, and a templated output directory can't be filled, so the video stays where it is.
- `--batch-pairs "/videos:/meta"` – pin a video path to a metadata path (file or directory).
- `--input-video-exts` / `--input-meta-exts` – limit processing to certain extensions (`all` or any video extension, such as `mkv`, `mp4`, `webm` / `all`, `json`, `nfo`).
- `--filter-prefix`, `--filter-suffix`, `--filter-contains`, `--filter-omits` – lightweight filename filters applied before work begins.
- `--no-file-overwrite` – keep originals around by renaming them before writing outputs.
- `--purge-original-video` – delete the original video once a new one is written from it. Without it, the original is kept where it is, under its own name; only the new video goes to the output directory. If the new video ends up with exactly the original's path (same folder, name and extension), the original is renamed `name_mbackup.ext` instead.
- `--output-directory` – place finished video/metadata pairs somewhere else.
- `--purge-metafile` – delete matching metadata files after successful processing (`json`, `nfo`, or `all`).
- `--write-nfo` – write a Kodi/Jellyfin-style `.nfo` sidecar next to the final video.
- `--meta-overwrite` / `--meta-preserve` – when adding metadata fields, overwrite or keep fields that already exist.

## Metadata Operations (`--meta-ops`)

Each entry follows `field:operation:value[:value]`. The last part is everything after the previous `:`, so `title:set:HELLO: MY TEXT` needs no escaping. A `:` in a middle part (e.g. the find text of `replace`) is written `\:`. A `regex-replace` pattern is wrapped in `[[ ]]` and passed to the regex engine untouched. Repeat the flag once per operation.

| Operation        | Example                                       | Effect |
| ---------------- | --------------------------------------------- | ------ |
| `set`            | `title:set:New Name`                          | Hard overwrite a field (including bulk credits via `all-credits`). |
| `prefix`         | `description:prefix:Draft - `                 | Add text to the start of the field if it exists. |
| `suffix`         | `title:suffix: (Remaster)`                    | Add text to the end of the field if it exists. |
| `replace`        | `summary:replace:foo:bar`                     | Replace substrings inside a field. |
| `replace-prefix` | `title:replace-prefix:[OLD] :[NEW] `          | Swap a matching prefix. |
| `replace-suffix` | `title:replace-suffix: DVD:: UHD`             | Swap a matching suffix. |
| `regex-replace`  | `title:regex-replace:[[^Show \d+ \| ]]:`      | Replace every regex match ([RE2 syntax](https://github.com/google/re2/wiki/Syntax)); `$1` inserts a capture group, `(?i)` ignores case, an empty replacement deletes. |
| `keep-after`     | `title:keep-after:\| `                       | Keep only the text after the first `\| ` (the `\| ` is dropped too). |
| `keep-before`    | `title:keep-before: \|`                      | Keep only the text before the first ` \|`. |
| `copy-to`        | `actors:copy-to:tags`                         | Copy a field’s contents into another field. |
| `paste-from`     | `title:paste-from:original-title`             | Reverse direction of `copy-to`. |
| `date-tag`       | `title:date-tag:prefix:ymd`                   | Insert a date tag at the `prefix` or `suffix`. |
| `delete-date-tag`| `title:delete-date-tag`                       | Remove every date tag from the field, in any date format. |

Date formats are `Ymd`, `ymd`, `Ydm`, `ydm`, `dmY`, `dmy`, `mdY`, `mdy`, `md`, and `dm` (capital `Y` is a four-digit year, lowercase `y` two digits).

Metarr will also attempt to infer missing descriptions from sibling fields. To fill fields missing from a site's metadata, download through Tubarr, whose scraper writes them into the metadata file.

## Filename Operations (`--filename-ops`)

Syntax mirrors metadata operations but targets the physical filename (without extension). `copy-to` and `paste-from` are metadata-only.

| Operation        | Example                           | Effect |
| ---------------- | --------------------------------- | ------ |
| `prefix`         | `prefix:[MOVIE] `                  | Add a static prefix. |
| `suffix`         | `suffix: (Remaster)`               | Add a static suffix. |
| `set`            | `set:Exact File Name`             | Replace the entire basename (one per run). |
| `replace`        | `replace:_ : `                     | Search/replace substrings. |
| `replace-prefix` | `replace-prefix:[OLD] :[NEW] `     | Swap prefixes. |
| `replace-suffix` | `replace-suffix: _v1:_final`       | Swap suffixes. |
| `regex-replace`  | `regex-replace:[[^(.*) - (\d{4})$]]:$2 $1` | Replace every regex match. |
| `keep-after`     | `keep-after:\| `                  | Keep only the text after the first `\| `. |
| `keep-before`    | `keep-before: \|`                 | Keep only the text before the first ` \|`. |
| `date-tag`       | `date-tag:prefix:ymd`             | Attach a formatted date. |
| `delete-date-tag`| `delete-date-tag`                 | Remove every date tag, in any date format. |

## Filtered Operations (`--filtered-meta-ops`, `--filtered-filename-ops`)

Each entry is one or more filters and one operation divided by `||`, applied only when every filter matches the file's metadata: `title:contains:Ep 5 | Show: Finale||title:keep-after:| `. Join several filters with `&&` to require all of them: `title:contains:cat&&duration:more-than:3600||title:prefix:[LONG CAT VIDEO] `. Neither side needs escaping, except a `||` or `&&` in a filter's value. For several operations under the same filters, repeat the filters on each entry.

With an NFO metafile, filters and `{{...}}` tags use its element names, such as `originaltitle:contains:Cats`. A repeated element's values are joined by commas.

Additionally, `--rename-style` quickly enforces common conventions: `spaces`, `underscores`, `fixes-only`, or `skip` (the default).

## Video and Audio Pipeline

- `--output-ext` – change the container/extension (`mp4`, `mkv`, `webm`, etc.). If a requested codec isn't allowed in the chosen container, Metarr falls back to copying the stream instead.
- `--transcode-video-codecs` / `--transcode-audio-codecs` – remap codecs via `input:output` pairs (e.g. `av1:h265`, `flac:aac`). A single value applies to every input. Audio and video already in the target codec are copied, with two exceptions: a pair such as `hevc:hevc` or `aac:aac` encodes it again on every run, and an arg for its codec that a finished file can be checked against encodes it once if the file doesn't match, unless `hevc:copy` or a plain `copy` is set. Those args are `-pix_fmt` in `--transcode-video-args`, and `-ac` and `-ar` in `--transcode-audio-args` (Opus always reads back as 48 kHz, so its `-ar` is never compared). Other args can't be checked on a finished file, so they never start an encode, and a `-vf` or `-af` left out this way logs a warning.
  - A resolution in `[ ]` after a video pair's source codec limits it to videos of that resolution: `h264[1080]:hevc` (1080p only), `h264[720-1080]:hevc`, `h264[1440+]:hevc` or `h264[<720]:copy` (everything below 720p, so `[<720]` and `[720+]` split at the same number; quote it in a shell). Resolution goes by the shorter side, in tiers of 144, 240, 360, 480, 720, 1080, 1440, 2160 (`4k`) and 4320 (`8k`), a video counting as the largest it reaches, so 1920×1200 is 1080p and a 1920×800 widescreen video is 720p. `[720+]:av1` names no source codec, so it covers every codec at 720p and up, and like a plain codec it keeps AV1 videos it covers as they are.
  - When several entries cover a video, the one naming the most about it wins: its codec first, then its compression level (`lc_`, `mc_`, `hc_`), then its resolution. So `lc_h264:av1` beats `h264[1080]:hevc` for a low-compression 1080p H.264 video, and `h264[1080]:hevc` beats `[720+]:av1`. Order doesn't matter, and overlapping resolutions for one source are refused. A video no entry covers is kept in its codec, or put in one the output container takes. Audio entries take no resolution.
  - A `?` after an entry's target encodes only if that saves space: `h264:av1?`, `[720+]:av1?`, or a plain `av1?` (quote it in a shell). Before encoding, Metarr copies 20-second samples of the stream (one per 12 minutes, at most 10, or the whole stream if it's under about 24 seconds), encodes them with the settings the full encode would use, and compares the two. If the encoded samples don't come out at least `--transcode-min-saving` percent smaller, the stream is handled as if no entry covered it. So `vp8:av1`, `mpeg2:av1` and `av1?` always convert VP8 and MPEG-2 to AV1, and anything else only if it shrinks. Entries without `?` are never checked, nor is a stream encoded again only for an arg in the exceptions above.
- `--transcode-min-saving` – how much smaller, in percent from 0 to 99, the samples of an entry ending in `?` must come out for it to encode (default 20, so the samples must come out at 80% of their size or less).
- `--transcode-min-vmaf` – the lowest VMAF score, from 0 to 100, every video sample of an entry ending in `?` must reach for it to encode (default 0, no check). Each encoded sample is scored against the copied part it came from, with the entry's own `-vf` run on that part too, so scaling or cropping it asks for isn't counted as loss. Videos up to 2560×1440 use the `vmaf_v0.6.1` model and larger ones `vmaf_4k_v0.6.1`, and videos well under the model's size are scaled up to it. Needs FFmpeg built with libvmaf; without it, Metarr logs a warning and checks the samples' size only. Already-compressed sources score lower when the encode smooths away their compression artifacts, even if it looks as good.
- `--transcode-min-avg-vmaf` – the lowest VMAF score, from 0 to 100, the video samples of an entry ending in `?` must reach on average for it to encode (default 0, no check). They're scored as for `--transcode-min-vmaf`, and either or both can be set. One weak sample is enough to fail `--transcode-min-vmaf`, so set it lower than this for the same quality.
- `--transcode-gpu` – pick `auto`, `cuda`, `vaapi`, `qsv`, `amf`, or `videotoolbox`. Supply device paths via `--transcode-gpu-node` when required.
- `--transcode-video-args` – FFmpeg arguments used only when encoding to a codec, one `codec:args` per flag (e.g. `av1:-crf 35 -preset 6`). Metarr converts `-crf`, `-pix_fmt` and `-vf` for the encoder that runs, including GPU encoders: a pixel format the encoder doesn't take is swapped for its equivalent (e.g. `yuv420p10le` becomes `p010le` on NVENC), or refused if it has none. CRF goes up to `51` for H.264 and HEVC and `63` for AV1, VP8 and VP9; out-of-range values are clamped. `-pass N` encodes in N passes (up to 3 for H.264, HEVC and MPEG-2, 2 for AV1, VP8 and VP9, clamped); H.264, HEVC, AV1 and MPEG-2 need `-b:v` rather than `-crf` for more than one pass, and GPU encoders always make one. `-b:v` is the target bitrate (e.g. `3M`), and a target above the source's own bitrate is lowered to it. A `codec[resolution]:args` flag is for videos of that resolution, written as in `--transcode-video-codecs` (e.g. `av1[1080]:-preset 8`, `av1[1440+]:-b:v 12M`). It's laid over the plain `codec:` flag, so what it sets replaces the plain one's and the rest still applies, and a video no resolution flag covers gets just the plain flag. One codec's resolution flags can't overlap. For H.264, HEVC and AV1, a resolution flag's `-crf` or `-b:v` replaces whichever of the two the plain flag has. The resolution is the source's, before any `-vf` scaling, so `av1[2160+]:-vf scale=-2:1080` brings 4K videos down to 1080p.
- `--video-compression-thresholds` – where a source video codec's compression levels change, for `lc_`, `mc_` and `hc_` entries, one `codec:` per flag. `hc<` is the bitrate high compression is below and `lc>` the one low compression is above (`mc<` is the same as `lc>`), comma-separated, e.g. `'h264:hc<2.5M,lc>5M'` or just `'h264:lc>5M'`; quote them in a shell. A `codec[resolution]:` flag is for videos of that resolution, written as in `--transcode-video-codecs`, and beats the plain `codec:` flag. The bitrates are compared with the video's own as written, whatever its frame rate. A threshold not given, or a codec or resolution without a flag, keeps Metarr's own, which never crosses one given: for H.264 at 1080p and 30 fps, high compression is below 2.5 Mbps and low above 5 Mbps. HEVC and VP9 take 0.6 times those, AV1 0.5 times and MPEG-2 twice, and they grow with the picture size and frame rate: 4K gets about 2.8 times the 1080p ones, and 60 fps 1.5 times the 30 fps ones.
- `--audio-compression-thresholds` – the same for source audio codecs, compared with the whole track's bitrate and taking no resolution, e.g. `'aac:hc<96k,lc>192k'`. Metarr's own go by the channel count: for stereo MP3 and AC-3, high compression is below 128 kbps and low above 256 kbps. AAC, E-AC-3 and Vorbis take 0.75 times those, Opus 0.6 times and MP2 and DTS 1.5 times, and a 5.1 track gets three times the stereo ones.
- `--transcode-audio-args` – FFmpeg arguments used only when encoding to an audio codec, one `codec:args` per flag (e.g. `aac:-b:a 160k -ac 2`). An `-af` runs before the channel layout filter Metarr gives Opus, and an `-ar` replaces the 48 kHz Metarr gives AC-3, E-AC-3 and DTS.
- `--extra-ffmpeg-args` – append custom switches to every FFmpeg command, e.g. `-movflags +faststart`. Options that only work when encoding belong in `--transcode-video-args` (`-crf`, `-pix_fmt`, `-vf`, `-pass`, `-b:v`) or `--transcode-audio-args` (`-af`, `-ac`, `-ar`, `-b:a`, `-q:a`).
- `--force-write-thumbnail` – run FFmpeg to write the thumbnail even when all metadata already matches.
- `--strip-thumbnail` – remove embedded artwork.
- `--thumbnail` – embed this image (a file path or http(s) URL) instead of the metadata's thumbnail, always writing it. A local file is used where it is. Can't be combined with `--strip-thumbnail`.
- `--skip-videos` – stop after metadata and filename updates.

Under the hood Metarr introspects the current codecs via FFprobe, caches available FFmpeg codecs, and only transcodes when needed. Thumbnail support handles both downloading remote artwork and copying embedded cover art when the container allows it.

## Resource & Execution Controls

- `--concurrency` – size of the worker pool (defaults to 5).
- `--max-cpu` – percentage cap that throttles work creation (default `101`, i.e. no cap).
- `--min-free-mem` – minimum free RAM required to start/continue batches (supports suffixes like `4GB`).
- `--debug` – log verbosity (0–5).
- `--benchmark` – writes Go profiling output (`cpu.prof`, `mem.prof`, `trace.out`) into `~/.metarr/benchmark`.

## Logging, Metrics, and Troubleshooting

- Timestamps go to both stderr and `~/.metarr/metarr.log`.
- When Tubarr runs Metarr, Metarr also sends its logs to that Tubarr, so they show on Tubarr's Logs page.
- Errors from multiple goroutines are collected and summarized once processing stops.
- Combine `--debug 5` with `--benchmark` to capture the sequences that led to a problematic file.

## Development Notes

- Run the test suite with `go test ./...`.
- Run `golangci-lint` or your preferred tooling before submitting patches.
- Avoid committing generated binaries (the repository already includes a prebuilt `metarr` binary at its root for convenience; rebuild it with `go build -o metarr ./cmd/metarr`).

---

Metarr is built to be composable: start with simple metadata normalization, then gradually add filename rules, GPU transcoding, and benchmarking as your workflow matures.
