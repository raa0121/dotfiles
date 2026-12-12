#!/usr/bin/env python3
"""VoiSona TTS bridge for the Muse Gadget (FNK0104B).

Runs next to VoiSona Talk. The gadget's patched firmware POSTs
reply text here; this bridge synthesizes it with VoiSona Talk (voice:
ui_ja_JP, the usual reply-voice parameters), converts the WAV to MP3 with
ffmpeg, and returns it as audio/mpeg for the gadget to play.

Usage:
    python voisona-tts-bridge.py

Endpoints:
    POST /tts     body: raw UTF-8 text  ->  200 audio/mpeg (or 4xx/5xx text)
    GET  /health  ->  200 text/plain status line

Environment:
    VOISONA_API   VoiSona Talk API base
                  (default http://127.0.0.1:32767/api/talk/v1, the local
                  Caddy proxy that adds the Authorization header)
    BRIDGE_PORT   listen port (default 8791)
    FFMPEG        ffmpeg executable (default C:\msys64\mingw64\bin\ffmpeg)

Requires: Python 3.10+, ffmpeg with libmp3lame, VoiSona Talk running with
its REST API enabled.
"""
import io
import json
import os
import re
import subprocess
import sys
import tempfile
import time
import urllib.request
import wave
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

API_BASE = os.environ.get("VOISONA_API", "http://127.0.0.1:32767/api/talk/v1")
PORT = int(os.environ.get("BRIDGE_PORT", "8791"))
FFMPEG = os.environ.get("FFMPEG", "C:\\msys64\\mingw64\\bin\\ffmpeg")
MAX_TEXT_CHARS = 1000          # gadget sends at most ~1023 bytes anyway
CHUNK_LIMIT = 450              # VoiSona API limit is 500 chars per request
GLOBAL_PARAMETERS = {
    "pitch": 45,
    "intonation": 1.12,
    "speed": 1.05,
    "alp": 0.0,
    "huskiness": 0,
    "volume": 0,
    "style_weights": [0.6, 0.3, 0.0, 0.0, 0.1],  # Normal, Happy, Angry, Sad, Sweet
}

# Talk directly to the API: never through a system proxy.
_opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def http_json(method, url, payload=None, timeout=30):
    data = None
    headers = {}
    if payload is not None:
        data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    with _opener.open(req, timeout=timeout) as r:
        return json.loads(r.read().decode("utf-8"))


def http_bytes(url, timeout=120):
    req = urllib.request.Request(url, method="GET")
    with _opener.open(req, timeout=timeout) as r:
        return r.read()


def clean_for_speech(text: str) -> str:
    """Strip what must not be read aloud (URLs, markdown, code fences)."""
    text = re.sub(r"```.*?```", "", text, flags=re.S)
    text = re.sub(r"!\[[^\]]*\]\([^)]*\)", "", text)
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    text = re.sub(r"https?://\S+", "", text)
    text = re.sub(r"<[^>]+>", "", text)
    text = re.sub(r"^#{1,6}\s*", "", text, flags=re.M)
    text = text.replace("**", "").replace("==", "").replace("`", "")
    return " ".join(text.split()).strip()


def split_chunks(text: str, limit: int = CHUNK_LIMIT) -> list[str]:
    sentences, buf = [], ""
    for ch in text:
        buf += ch
        if ch in "。！？":
            sentences.append(buf)
            buf = ""
    if buf:
        sentences.append(buf)
    chunks, cur = [], ""
    for s in sentences:
        if len(cur) + len(s) <= limit:
            cur += s
        else:
            if cur:
                chunks.append(cur)
            while len(s) > limit:
                chunks.append(s[:limit])
                s = s[limit:]
            cur = s
    if cur:
        chunks.append(cur)
    return [c for c in chunks if c.strip()]


def synthesize_chunk(text: str) -> bytes:
    payload = {
        "destination": "memory",
        "force_enqueue": True,
        "language": "ja_JP",
        "voice_name": "ui_ja_JP",
        "voice_version": "2.0.0",
        "global_parameters": GLOBAL_PARAMETERS,
        "text": text,
    }
    resp = http_json("POST", f"{API_BASE}/speech-syntheses", payload)
    uuid = resp.get("uuid")
    if not uuid:
        raise RuntimeError(f"synthesis rejected: {str(resp)[:200]}")
    for _ in range(120):
        time.sleep(1)
        state = http_json("GET", f"{API_BASE}/speech-syntheses/{uuid}").get("state")
        if state == "succeeded":
            break
        if state == "failed":
            raise RuntimeError(f"synthesis failed (uuid {uuid})")
    else:
        raise RuntimeError("synthesis timed out")
    return http_bytes(f"{API_BASE}/speech-syntheses/{uuid}/wav")


def concat_wavs(wavs: list[bytes]) -> bytes:
    if len(wavs) == 1:
        return wavs[0]
    out = io.BytesIO()
    with wave.open(io.BytesIO(wavs[0]), "rb") as w0:
        params = w0.getparams()
    with wave.open(out, "wb") as w:
        w.setparams(params)
        for b in wavs:
            with wave.open(io.BytesIO(b), "rb") as r:
                w.writeframes(r.readframes(r.getnframes()))
    return out.getvalue()


def wav_to_mp3(wav_bytes: bytes) -> bytes:
    with tempfile.TemporaryDirectory() as d:
        wp = os.path.join(d, "in.wav")
        mp = os.path.join(d, "out.mp3")
        with open(wp, "wb") as f:
            f.write(wav_bytes)
        r = subprocess.run(
            [FFMPEG, "-y", "-v", "error", "-i", wp,
             "-codec:a", "libmp3lame", "-b:a", "48k", "-ac", "1", "-ar", "24000", mp],
            capture_output=True, text=True, timeout=120,
        )
        if r.returncode != 0:
            raise RuntimeError(f"ffmpeg failed: {r.stderr[:300]}")
        with open(mp, "rb") as f:
            return f.read()


def synthesize_mp3(text: str) -> bytes:
    chunks = split_chunks(text)
    if not chunks:
        raise ValueError("empty text")
    print(f"[tts] {len(text)} chars -> {len(chunks)} chunk(s)", flush=True)
    wavs = [synthesize_chunk(c) for c in chunks]
    return wav_to_mp3(concat_wavs(wavs))


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        print(f"[{self.log_date_time_string()}] {fmt % args}", flush=True)

    def _send(self, code, body, ctype):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/health":
            ff = "ok"
            try:
                subprocess.run([FFMPEG, "-version"], capture_output=True, timeout=10)
            except Exception as e:
                ff = f"missing ({e})"
            self._send(200, f"bridge ok, ffmpeg: {ff}, api: {API_BASE}\n".encode(),
                       "text/plain; charset=utf-8")
        else:
            self._send(404, b"not found\n", "text/plain")

    def do_POST(self):
        if self.path != "/tts":
            self._send(404, b"not found\n", "text/plain")
            return
        try:
            n = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(n) if n > 0 else b""
            text = clean_for_speech(raw.decode("utf-8", errors="replace"))
            if not text:
                self._send(400, b"empty text\n", "text/plain")
                return
            if len(text) > MAX_TEXT_CHARS:
                text = text[:MAX_TEXT_CHARS]
            t0 = time.time()
            mp3 = synthesize_mp3(text)
            print(f"[tts] done in {time.time() - t0:.1f}s, {len(mp3)} bytes MP3", flush=True)
            self._send(200, mp3, "audio/mpeg")
        except Exception as e:
            print(f"[tts] ERROR: {e}", flush=True)
            self._send(502, f"tts failed: {e}\n".encode("utf-8", errors="replace"),
                       "text/plain; charset=utf-8")


def main():
    server = ThreadingHTTPServer(("0.0.0.0", PORT), Handler)
    print(f"voisona-tts-bridge listening on 0.0.0.0:{PORT} (api: {API_BASE})", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass


if __name__ == "__main__":
    sys.exit(main())
