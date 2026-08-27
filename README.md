# AI Caption Generator

A Go web app that generates social media captions using an LLM API.
Built with only the standard library (`net/http`, `html/template`,
`encoding/json`) — no external Go dependencies.

## How it works

1. User submits a topic (and optional tone) via a plain HTML form.
2. The server builds a prompt and calls Groq's OpenAI-compatible
   chat completions endpoint (`llama-3.3-70b-versatile`) using
   `net/http` directly.
3. The AI's response is parsed with `encoding/json` and rendered
   back into the page with `html/template`.

## 1. Get a free API key (takes ~2 minutes)

1. Go to https://console.groq.com and sign up (no credit card required).
2. Go to **API Keys** → **Create API Key**.
3. Copy the key — you'll need it as `GROQ_API_KEY`.

## 2. Run it locally

```bash
export GROQ_API_KEY=your_key_here
go run .
```

Then open http://localhost:8080

## 3. Deploy it live (Render, free tier)

1. Push this folder to a new GitHub repo.
2. Go to https://render.com → **New** → **Blueprint** → connect your repo.
   Render will read `render.yaml` automatically.
   (If you'd rather set it up manually: **New Web Service**, runtime **Go**,
   build command `go build -o app .`, start command `./app`.)
3. When prompted, paste your `GROQ_API_KEY` as an environment variable.
4. Deploy. Render gives you a public URL like
   `https://ai-caption-generator.onrender.com` — that's what goes on
   your Linktree.

Note: Render's free tier spins down after inactivity, so the first
request after a while takes ~30-50 seconds to wake up. Worth
mentioning if your mentor tries it cold.

## Possible talking points for your mentor

- Why standard library only for the HTTP + JSON layer (no SDK) —
  shows you understand what an SDK is abstracting.
- Error handling: distinguishing "no API key set", "API returned
  non-200", and "malformed response" instead of one generic error.
- Where you'd add next: request timeouts (`context.WithTimeout` on
  the outgoing API call), rate limiting per user, streaming the
  response instead of waiting for the full completion.
