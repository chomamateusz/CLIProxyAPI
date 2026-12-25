# CLI Proxy API

English | [中文](README_CN.md) | [日本語](README_JA.md)

If you want to use CLIProxyAPI on your desktop, we recommend our [EasyCLIProxyAPI](https://github.com/router-for-me/EasyCLIProxyAPI) desktop client. It provides a graphical configuration UI, automatic updates, system tray integration, and one-click start/stop for the CLIProxyAPI service.

CLIProxyAPI is a proxy server that provides OpenAI/Gemini/Claude/Codex/Grok compatible API interfaces for CLI.

You can access the following providers locally and with multiple CLI accounts through any OpenAI (including Responses), Gemini (including Interactions), or Claude-compatible client or SDK.

<table>
<tbody>
    <tr>
        <th align="center" width="100">Provider</th>
        <th align="center">Description</th>
    </tr>
    <tr>
        <td align="center"><a href="https://www.kimi.com/code/?aff=cliproxyapi"><img src="./assets/logo/kimi.svg" alt="Kimi" width="28" height="28" /></a></td>
        <td>Kimi series models (Kimi K3.1 Pro, K3.1 Pro Highspeed, K3, K2.8 Preview, etc.). <a href="https://platform.kimi.ai/docs/guide/kimi-k3-quickstart">Kimi K3</a> is Moonshot AI’s previous-generation flagship and the world’s first open 3T-class model. With 2.8 trillion parameters, native vision, and a 1-million-token context window, K3 is built for long-horizon coding, knowledge work, and reasoning. CLIProxyAPI supports Kimi through OAuth or compatible API interfaces. Try a <strong>Kimi Code plan</strong> (<a href="https://www.kimi.com/code?aff=cliproxyapi">中文站</a> | <a href="https://www.kimi.ai/code?aff=cliproxyapi">Global</a>), or get an <strong>API key</strong> from the Kimi Open Platform (<a href="https://platform.kimi.com?track_id=track-f15622e7182046baa22ca35e006e13a7&aff=cliproxyapi">中文站</a> | <a href="https://platform.kimi.ai?track_id=track-8a28e4b291d84f62af2fccc3e7a21cb3&aff=cliproxyapi">Global</a>). Thanks to Kimi for supporting CLIProxyAPI and the open-source community!</td>
    </tr>
    <tr>
        <td align="center"><a href="https://developers.openai.com/api/docs/models"><img src="./assets/logo/openai.svg" alt="OpenAI" width="28" height="28" /></a></td>
        <td>OpenAI GPT-6 models (GPT-6 Astra, GPT-6.1 Sol, GPT-6.1 Terra, GPT-6 Luna), including access through Codex OAuth. Astra is the flagship for complex reasoning and coding, Sol balances capability and cost, Terra focuses on visual reasoning and computer use, and Luna handles focused, high-volume work.</td>
    </tr>
    <tr>
        <td align="center"><a href="https://www.anthropic.com/claude/fable"><img src="./assets/logo/claude.svg" alt="Anthropic" width="28" height="28" /></a></td>
        <td>Anthropic Claude models (Claude Fable 5.1, Claude Opus 5.5, Claude Sonnet 5.5, Claude Haiku 5.5). Fable 5.1 is built for ambitious, long-running coding and knowledge work; Opus 5.5 brings strong agentic coding at a lower cost.</td>
    </tr>
    <tr>
        <td align="center"><a href="https://antigravity.google/"><img src="./assets/logo/antigravity.svg" alt="Antigravity" width="28" height="28" /></a></td>
        <td>Google Gemini models include Gemini 4 Argon and Gemini 3.8 Flash. CLIProxyAPI supports Gemini API, AI Studio, Vertex AI, Gemini CLI, and Antigravity accounts; model availability varies by channel. Gemini 3.8 Flash is Google's latest Flash model for long-horizon software engineering and agentic workflows. Antigravity's <a href="https://antigravity.google/docs/models/">official model availability</a> lists Claude Sonnet 5.5 (thinking) and Claude Opus 5.5 (thinking) for Google AI Pro (non-trial), Google AI Ultra, and Enterprise.</td>
    </tr>
    <tr>
        <td align="center"><a href="https://docs.x.ai/developers/grok-4-7"><img src="./assets/logo/xai.svg" alt="xAI" width="28" height="28" /></a></td>
        <td>xAI Grok models (Grok 4.7, Grok 4.7 Build Fast, etc.). Grok 4.7 is SpaceXAI's latest model for coding, agentic tasks, and knowledge work.</td>
    </tr>
    <tr>
        <td align="center"><a href="https://dev.meta.ai/docs/overview"><img src="./assets/logo/meta.svg" alt="Meta" width="28" height="28" /></a></td>
        <td>Meta Muse models (Muse Wonder Full, Muse Wonder, Muse Spark 1.3, etc.). CLIProxyAPI supports Muse Code accounts through Meta login and Meta Model API keys, with Muse Spark 1.3 for coding and agentic workflows. Meta has announced Muse Wonder for Meta Model API and Muse Code, and Muse Wonder Full for Muse Code subscribers.</td>
    </tr>
    <tr>
        <td align="center"><a href="https://devin.ai/cli">Devin</a></td>
        <td>Devin models (SWE-2, SWE-2 Flash, GPT-6 Astra, Claude Fable 5.1, etc.). Connect a Devin account with <code>--devin-login</code> to route the models available to that account.</td>
    </tr>
</tbody>
</table>


## Sponsor

[![https://www.packyapi.com/register?aff=cliproxyapi](./assets/packycode-en.png)](https://www.packyapi.com/register?aff=cliproxyapi)

Thanks to PackyCode for sponsoring this project!

PackyCode is a reliable and efficient API relay service provider, offering relay services for Claude Code, Codex, Gemini, and more.

PackyCode provides special discounts for our software users: register using <a href="https://www.packyapi.com/register?aff=cliproxyapi">this link</a> and enter the "cliproxyapi" promo code during recharge to get 10% off.

---

<table>
<tbody>
<tr>
<td width="180"><a href="https://www.aicodemirror.ai/register?invitecode=TJNAIF"><img src="./assets/aicodemirror.png" alt="AICodeMirror" width="150"></a></td>
<td>Thanks to AICodeMirror for sponsoring this project! AICodeMirror provides official high-stability relay services for Claude Code / Codex / Gemini, with enterprise-grade concurrency, fast invoicing, and 24/7 dedicated technical support. Claude Code / Codex / Gemini official channels at 38% / 2% / 9% of original price, with extra discounts on top-ups! AICodeMirror offers special benefits for CLIProxyAPI users: register via <a href="https://www.aicodemirror.ai/register?invitecode=TJNAIF">this link</a> to enjoy 20% off your first top-up, and enterprise customers can get up to 25% off!</td>
</tr>
<tr>
<td width="180"><a href="https://apikey.fan/register?aff=CLIProxyAPI"><img src="./assets/apikey.png" alt="APIKEY.FUN" width="150"></a></td>
<td>Thanks to APIKEY.FUN for sponsoring this project! APIKEY.FUN is a professional enterprise-grade AI relay platform dedicated to providing stable, efficient, and low-cost AI model API access for enterprises and individual developers. The platform supports popular mainstream models such as Claude, OpenAI, and Gemini, with prices as low as 7% of the official price. Register through this project's <a href="https://apikey.fan/register?aff=CLIProxyAPI">exclusive link</a> to enjoy a special <b>permanent 5% top-up discount</b>.</td>
</tr>
<tr>
<td width="180"><a href="https://api.fenno.ai/s/9LRu"><img src="./assets/fennoai.png" alt="Fenno.ai" width="150"></a></td>
<td>Thanks to <strong>Fenno.ai</strong> for sponsoring this project! Fenno.ai is an API relay service for coding, with a focus on Codex. It brings coding models such as GPT, Claude, and Grok together under one API key, supports both OpenAI and Anthropic protocols, and works directly with popular coding tools such as Codex, Claude Code, Cline, and OpenCode. It supports B2B settlement and invoicing for entities in China and abroad. <strong>New users can <a href="https://api.fenno.ai/s/9LRu">try $50 in credits for $1.99</a>. Earn up to 20% referral commission: the more friends you refer, the more you can earn.</strong></td>
</tr>
<tr>
<td width="180"><a href="https://s.qiniu.com/7zUJri"><img src="./assets/qiniucloud.png" alt="Qiniu Cloud AI" width="150"></a></td>
<td>Thanks to <strong>Qiniu Cloud</strong> for sponsoring this project! Qiniu Cloud (02567.HK) operates an enterprise-grade MaaS platform that provides one-stop access to 150+ leading global models. It supports protocols from major model providers and processes text, images, audio, video, and files, serving more than 1.8 million enterprise developers. <strong>New enterprise users can claim 20 million free tokens. As part of the year-end promotion, new users can <a href="https://www.qiniu.com/ai/free-models/conatus-2026?utm_source=CLIProxyAPI&amp;utm_medium=oss&amp;utm_campaign=comatus_202611&amp;utm_content=readme">get up to 1 billion free tokens per day</a>.</strong></td>
</tr>
<tr>
<td width="180"><a href="https://cubence.com/signup?code=CLIPROXYAPI&source=cpa"><img src="./assets/cubence.png" alt="Cubence" width="150"></a></td>
<td>Thanks to Cubence for sponsoring this project! Cubence is a reliable and efficient API relay service provider, offering relay services for Claude Code, Codex, Gemini, and more. Cubence provides special discounts for our software users: register using <a href="https://cubence.com/signup?code=CLIPROXYAPI&source=cpa">this link</a> and enter the "CLIPROXYAPI" promo code during recharge to get 10% off.</td>
</tr>
<tr>
<td width="180"><a href="https://bestproxy.com/?keyword=ayh7otlb"><img src="./assets/bestproxy.png" alt="Bestproxy" width="150"></a></td>
<td>Bestproxy provides high-purity residential IPs with dedicated one-IP-per-account support. 🟡Residential Proxy - &#36;0.5/GB；🟡Static Residential Proxy - Starting at &#36;3/IP；🟡Unlimited Residential Proxy - Starting at &#36;67/Day.  ✅<a href="https://bestproxy.com/?keyword=ayh7otlb">Get Free Trial.</a></td>
</tr>
<tr>
<td width="180"><a href="https://www.swiftproxy.net/?code=PR67S9A95"><img src="./assets/swiftproxy.png" alt="Swiftproxy" width="150"></a></td>
<td>Swiftproxy provides 90M+ clean residential IPs across 220+ locations, supporting HTTP(S)/SOCKS5, IP rotation, Sticky Sessions, and precise location targeting. It helps AI API tools and automation workflows access online services reliably from different locations, making it ideal for API requests, web access, data collection, and location-based testing. Residential proxies from &#36;0.7/GB. Free testing is available, with 10% off using code PROXY90. <a href="https://www.swiftproxy.net/?code=PR67S9A95">Try Swiftproxy Now</a></td>
</tr>
<tr>
<td width="180"><a href="https://pateway.ai/?ch=jjvdb"><img src="./assets/patewayai.png" alt="PatewayAI" width="150"></a></td>
<td>PatewayAI is an API relay service provider for experienced AI developers, with full support for the Claude and Codex model families. All models come from high-quality official channels, with no dilution or counterfeiting, and transparent, verifiable billing details. Economy mode starts at just 5% of the official price. Register through <a href="https://pateway.ai/?ch=jjvdb">this link</a> to receive trial credits and participate in occasional promotions for free credits. The platform also supports enterprise-grade concurrency, a dedicated management dashboard, formal contracts and invoices, and two-way referral rewards of up to &#36;150.</td>
</tr>
<tr>
<td width="180"><a href="https://kedaya.ai/register?aff=824X8RAHCYXM"><img src="./assets/kedaya.jpg" alt="kedaya.ai" width="150"></a></td>
<td>kedaya.ai is a stable and efficient AI model API relay service provider, covering leading models including Claude, GPT, Gemini, Grok, Antigravity, and DeepSeek. It supports native OpenAI (including Responses), Anthropic, and Gemini protocols, enabling seamless integration with clients such as CLIProxyAPI, Claude Code, Codex, Gemini CLI, and Grok CLI. OpenAI and Grok model prices can be as low as 0.1% of official rates! <a href="https://kedaya.ai/register?aff=824X8RAHCYXM">Exclusive registration link</a>.</td>
</tr>
<tr>
  <td width="180"><a href="https://apipdx.com"><img src="./assets/paidaxing.gif" alt="Paidaxing" width="150"></a></td>
  <td>
    🎁 <b>[5 free credits on sign-up!]</b> Promo code <code>CLIPROXYAPI</code> — enter it and it lands instantly, no ticket required!<br>
    🚀 <b>One-stop AI gateway:</b> Claude, GPT, Gemini, DeepSeek, KIMI, GLM and other mainstream models all in one place — one key gets you the whole lineup.<br>
    💰 <b>Cheap:</b> GPT as low as <b>0.06折</b> (0.6% of list price), DeepSeek / KIMI / GLM as low as <b>4折</b> (40% of list price) — the more you run, the more you save; heavy daily calls won't hurt a bit.<br>
    🛡️ <b>Stable:</b> High-availability lines stay online around the clock, compatible with Claude Code, Codex and other common clients — it won't drop when it matters.<br><br>
    👉 Paidaxing VIP portal: <a href="https://apipdx.com">https://apipdx.com</a><br>
    💬 Promo code: <code>CLIPROXYAPI</code> (enter it at sign-up and 5 credits are added directly)
  </td>
</tr>
<tr>
<td width="180"><a href="https://www.deepsiderapi.com/?utm_source=CLIProxyAPI"><img src="./assets/deepsiderapi.png" alt="DeepSider API" width="150"></a></td>
<td>Access leading AI models like GPT, Claude, Gemini, and DeepSeek—all in one place. We connect through official channels from major providers, with no shared account pools or reverse engineering. Save up to 71% compared with official rates. Track your usage in real time with transparent billing, and access AI at a lower cost. <a href="https://www.deepsiderapi.com/?utm_source=CLIProxyAPI">Try DeepSider API</a>.</td>
</tr>
<tr>
<td width="180"><a href="https://origincoder.com/"><img src="./assets/origincoder.png" alt="OriginCoder" width="150"></a></td>
<td><strong><a href="https://origincoder.com">OriginCoder</a> is an enterprise-grade AI gateway designed for low latency, reliability, and high concurrency.</strong> <strong>We build and operate our Claude Max and GPT Pro account pools entirely in-house. Pools that maintain full model performance are priced at 30–40% of official rates, and we publish each pool’s performance status in real time.</strong> Access <strong>GPT, Claude, Grok, Gemini-4-Carbon, DeepSeek, and other leading AI models</strong> through coding tools such as <strong>Claude Code and Codex</strong>. Use it for <strong>AI chat, coding assistance, image generation, and video generation</strong>. We operate overseas in compliance with local regulations and have <strong>served more than 15,000 customers since launching in August 2025</strong>. Our pricing is transparent, with <strong>no overage fees and top-ups starting at CNY 10</strong>. We keep the service running smoothly during peak hours through <strong>24/7 monitoring, redundant account pools, and automatic failover between nodes</strong>. <a href="https://origincoder.com/monitor">Check our service status</a>. <strong>We protect your privacy by not storing conversation content.</strong> We support <strong>business payments and invoicing</strong>. Our support team <strong>responds within 3 minutes</strong>, and our technical team is available <strong>24/7</strong>. Users in mainland China can connect through our <a href="https://cn.origincoder.com">China-optimized gateway</a>.</td>
</tr>
<tr>
<td width="180"><a href="https://visioncoder.cn/"><img src="./assets/visioncoder.svg" alt="VisionCoder" width="150"></a></td>
<td><strong><a href="https://visioncoder.cn/">VisionCoder</a> | China’s OpenRouter — one API for leading Chinese and global AI models.</strong> Access <strong>DeepSeek, Qwen, Kimi, GLM, GPT, Claude, Gemini, and Grok</strong>, with intelligent routing across suppliers and automatic failover. <strong>Failed requests are free, pricing is public, and every charge can be verified.</strong> Works with coding tools such as Claude Code and Codex, with <strong><a href="https://visioncoder.cn/me/keys">one-click import into CC Switch and WorkBuddy</a></strong>. Teams can purchase centrally, assign subscription packages by seat, and reclaim them for reassignment, with business bank transfers and invoicing supported. <strong>Supplier applications are open: list your model endpoints and earn traffic based on quality. Monthly settlement to business bank accounts, itemized usage records, and customer billing and invoicing handled by VisionCoder.</strong> Join the <a href="https://visioncoder.cn/challenge">VibeCoding Challenge</a> for <strong>CNY 2,350 in top-up credits per round</strong>, including <strong>CNY 1,000 in top-up credits for first place</strong>.</td>
</tr>
<tr>
<td width="180"><a href="https://api.10dianai.com/sign-up?aff=M7Gn"><img src="./assets/10dian-api.png" alt="10dian-API" width="150"></a></td>
<td><strong>10dian-API</strong><br>One key to call on AI from around the world!<br>10dian-API brings leading AI models and protocols together in one API that works with popular clients. Independent developers, AI enthusiasts, and teams get the same access, including stable connections for high volumes of concurrent requests. Prices are low, billing multipliers are public, and you get the model you choose without substitutions. The service accepts multiple top-up methods and can also pay for popular AI subscriptions on your behalf.<br>👉 <a href="https://api.10dianai.com/sign-up?aff=M7Gn">Sign up</a></td>
</tr>
<tr>
<td width="180"><a href="https://subrouter.ai/register?aff=nP93"><img src="./assets/subrouter-logo.svg" alt="SubRouter" width="150"></a></td>
<td>
<strong>SubRouter</strong><br>
<strong>🚀 All-in-One AI Models — Register &amp; Get 1,000,000 Free Tokens!</strong>
<p>🎁 Free Trial Offer: <a href="https://subrouter.ai/register?aff=nP93">Sign up now</a> to immediately receive 1,000,000 FREE tokens for testing!</p>
<ul>
<li>All Top Models in One Place: Switch freely between Claude, GPT, Gemini, Grok, and DeepSeek with a single API key.</li>
<li>Smart Routing &amp; Auto-Failover: Intelligent load balancing automatically switches failed nodes to keep your requests running smoothly.</li>
<li>100% Transparent Billing: Every single API call displays the exact routing path and real-time cost.</li>
<li>Balance Never Expires: True pay-as-you-go pricing—your credits stay valid forever with no monthly expiration.</li>
<li>Flexible Top-Ups: Supports USDT, Visa, WeChat Pay, and Alipay.</li>
</ul>
👉 Claim Your 1M Free Tokens: <a href="https://subrouter.ai/register?aff=nP93">https://subrouter.ai/register?aff=nP93</a>
</td>
</tr>
</tbody>
</table>

## Overview

- OpenAI/Gemini/Claude/Grok compatible API endpoints for CLI models
- OpenAI Codex support (GPT models) via OAuth login
- Claude Code support via OAuth login
- Grok Build support via OAuth login
- Streaming, non-streaming, and WebSocket responses where supported
- Function calling/tools support
- Multimodal input support (text and images)
- Multiple accounts with round-robin load balancing (Gemini, OpenAI, Claude, Grok)
- Simple CLI authentication flows (Gemini, OpenAI, Claude, Grok)
- Generative Language API Key support
- AI Studio Build multi-account load balancing
- Claude Code multi-account load balancing
- OpenAI Codex multi-account load balancing
- Grok Build multi-account load balancing
- OpenAI-compatible upstream providers via config (e.g., OpenRouter)
- Reusable Go SDK for embedding the proxy (see `docs/sdk-usage.md`)

## Getting Started

CLIProxyAPI Guides: [https://help.router-for.me/](https://help.router-for.me/)

[Claude Code with a Codex backend](examples/claude-code-codex/README.md): optional visible progress, classifier routing, image-tool pass-through, and latency diagnostics.

## Management API

see [MANAGEMENT_API.md](https://help.router-for.me/management/api)

## Fleet fork

This fork (branch `fleet`, rebased on upstream `main`) adds per-client-key policies, a management endpoint for temporary credential blocks, quota-aware routing strategies and scoped key-issuer credentials. Upstream behaviour is unchanged when none of the new configuration is present.

### Per-client-key policy

`access.api-keys` entries may be plain strings (unchanged) or objects. Patterns use `*` and are case-insensitive. Credential patterns match the auth file name in the auth dir, with or without `.json`, or the credential ID.

```yaml
access:
  api-keys:
    - key: "<macbook-key>"
      name: macbook
    - key: "<m1-key>"
      name: m1
      excluded-models: ["claude-fable-*"]
```

A request for a model outside the policy answers `403`:

```json
{"error":{"message":"model claude-fable-5-1 is not allowed for this API key","type":"permission_error","code":"model_not_allowed"}}
```

`/v1/models`, the Anthropic model listing and `/v1beta/models` only list models the key may use, and credential selection only considers credentials the key may use.

### Temporary credential block

Block one Claude credential for the `m1` key by editing `config.yaml` (the file watcher applies it without a restart):

```yaml
access:
  api-keys:
    - key: "<m1-key>"
      name: m1
      excluded-models: ["claude-fable-*"]
      excluded-credentials: ["claude-work.json"]
```

Or through the management API (same `X-Management-Key` / Bearer auth as the other management endpoints; responses never contain key material):

```sh
# read
curl -H "X-Management-Key: $MGMT" http://host:8317/v8/management/client-key-policies/m1
# block
curl -X PATCH -H "X-Management-Key: $MGMT" -H 'Content-Type: application/json' \
  -d '{"add":{"excluded-credentials":["claude-work.json"]}}' \
  http://host:8317/v8/management/client-key-policies/m1
# unblock
curl -X PATCH -H "X-Management-Key: $MGMT" -H 'Content-Type: application/json' \
  -d '{"remove":{"excluded-credentials":["claude-work.json"]}}' \
  http://host:8317/v8/management/client-key-policies/m1
```

`GET /v8/management/client-key-policies` lists every entry (by `name` or zero-based `index`), `PUT` replaces the four lists.

### Routing strategies

```yaml
routing:
  strategy: nearest-reset   # or most-used
```

- `nearest-reset`: within a provider, among credentials eligible for the request, pick the one whose rate-limit window resets soonest; credentials in cooldown or at their limit are skipped; ties go to the higher utilisation; credentials without a quota sample come after sampled ones.
- `most-used`: highest utilisation first, ties go to the soonest reset; same skipping rules.

Both read the rate-limit headers the proxy already records per credential (`x-codex-primary-*` for Codex, `anthropic-ratelimit-unified-5h-*` for Claude). Providers without such headers fall back to fill-first order.

### Claude retry headers

Claude 429 responses on the Anthropic and OpenAI-compatible routes carry the proxy's own availability in `anthropic-ratelimit-unified-status: rejected`, `anthropic-ratelimit-unified-reset` (epoch seconds), `anthropic-ratelimit-unified-representative-claim` and `Retry-After`. The reset is the earliest release among credentials eligible for the caller and model, after each credential's applicable cooldowns and rejected quota windows have all ended; the Fable weekly window does not block other models. These values override stale upstream headers for fresh refusals, refusals replayed inside the retry guard, and local cooldown errors, without changing provider response bodies. Eligibility includes the caller's policy for mapped execution models, even when the route is registered under multiple providers. With no known quota block, an eligible unblocked credential, or only a transient backoff on the first credential to recover, upstream headers remain untouched. A generic 429 cooldown is not evidence of a usage limit: synthesis requires a `credential_quota` cooldown or a unified window with status `rejected` that a provider response sent and that applies to the model; background usage samples never count, even at 100%. A representative claim alone is not evidence of rejection. Per-minute throttles retain their upstream headers and body. A stored representative claim is reused only for the credential that recovers first. The same filtered error headers are carried by Responses WebSocket error events and model-execution stream errors. Each synthesized set logs the same opaque credential label used by `/v1/fleet/limits`. This uses in-memory observations only, adds no configuration and leaves other providers unchanged.

### Use-or-lose routing

To drain weekly capacity before it expires while retaining per-account prompt caches, use the recommended configuration:

```yaml
routing:
  strategy: use-or-lose
  session-affinity: true
  use-or-lose:
    short-window-cap-pct: 95
    drain-ending-credentials: true
    drain-ending-resets: true
    auto-redeem-expiring-resets: false
```

For `use-or-lose`, `session-affinity` defaults to `true` only when the key is absent, including when switching via `PUT routing/strategy`. An explicit `false`, including one previously written by the management panel, is respected and opts into per-request ranking. Set it to `true` or remove the key to enable affinity. Other strategies keep their existing defaults. The config watcher applies this without a restart. Roll back the routing policy by setting `routing.strategy` to `nearest-reset` (restore the previous session-affinity setting if changed). The other strategies retain their existing behaviour.

- Rank by the all-model weekly reset, or the Fable weekly reset for Fable requests when a usable Fable weekly reading exists (utilisation present, reset still in the future and observation less than seven days old). Otherwise, use the all-model weekly window. A Fable weekly window can come from an earlier Fable response even if the newest response is for Opus. Codex uses its primary or secondary seven-day window, not its five-hour reset.
- Capacity has three tiers: credentials with room in both windows first, five-hour-capped credentials with weekly capacity second, and weekly-limited credentials last. The five-hour cap is `routing.use-or-lose.short-window-cap-pct` (default 95; valid range greater than 1 through 100; omitted or invalid values use 95). A binding weekly window at 100% or with status `rejected` is weekly-limited, even if its five-hour window has room. Each limit is ignored after its reset. If every eligible credential is weekly-limited, use the normal weekly ranking within that tier; quota headers alone never exclude every credential or trigger an extra upstream call.
- Among resets within one hour of the earliest reset, prefer lower utilisation; equal utilisation prefers the earlier reset, then existing input order. Anchoring the tie group to the earliest reset avoids inconsistent pairwise comparisons across three or more accounts.
- With `routing.use-or-lose.drain-ending-credentials` (default `true`; management path `/v8/management/config/routing/use-or-lose/drain-ending-credentials`), a credential with an end date ranks by the earlier of its weekly reset and that end date, so its quota is spent before the subscription ends. `false` ranks by the weekly reset only.
- With `routing.use-or-lose.drain-ending-resets` (default `true`; management path `/v8/management/config/routing/use-or-lose/drain-ending-resets`; effective only while `drain-ending-credentials` is on), a Claude credential with an end date and `n` unused reset grants for the ranked weekly window ranks by the earliest of its weekly reset, its end minus `n` × 7 days, and the earliest end among those grants. A grant can only be redeemed while the account is at its limit, and each redeemed grant brings a fresh week of quota, so the account has to be emptied early enough to redeem every grant and spend the refill before the end. For Fable requests ranked by the Fable weekly window, only grants that clear `seven_day_overage_included` count; otherwise only grants that clear `seven_day` count. `n` comes from the latest grant sample (see Credential end dates) and is `0` without a sample or when the sample is older than 24 hours. A binding time already in the past is the most urgent reset: such credentials rank ahead of every future reset and tie with each other on utilisation. Capacity tiers are unchanged, so a five-hour-capped or weekly-limited ending credential still yields to credentials with room. `false` keeps the end-date rule only. Ranking only reads grant status; redeeming is the separate opt-in below.
- With `routing.use-or-lose.auto-redeem-expiring-resets` (default `false`; management path `/v8/management/config/routing/use-or-lose/auto-redeem-expiring-resets`), the proxy redeems a Claude OAuth credential's banked reset grant shortly before the grant expires. It applies under every routing strategy, and while it is off or unset the proxy never sends a redeem request.
  - `auto-redeem-before-expiry-minutes` (default 30, 5 to 1440) sets how long before the grant's end the proxy may act, and `auto-redeem-min-usage-pct` (default 50, 0 to 100) the usage that at least one window cleared by the grant must have reached unless the provider reports the account at its limit; `0` still requires some usage. Both have a management path next to the switch, and invalid values log a warning and use the default. Changes apply without a restart.
  - Right before redeeming, the proxy reads the grant status again and requires an eligible account outside its cooldown and a grant that is usable now, has resets left, has started, is not paused and ends within the configured time. A grant that needs the limit waits for the limit, a grant without an end date is never redeemed, and neither is one that would give back an unused week.
  - Each grant and end date gets one request id and one successful redeem. An unconfirmed answer (timeout, unexpected response or `429`) is retried at most twice with the same id, two minutes apart, after a new status read shows the reset is still there. The record is kept in memory, so a restart forgets it.
  - After a redeem the credential's quota cooldown and recorded limits are cleared and its usage and grant status are read again. Each attempt logs the opaque credential label, grant id, result, grant end and usage percentage.
- Disabled credentials, model exclusions, per-key credential policies and backend cooldowns retain their existing eligibility rules. Existing credential priorities and Codex websocket preference apply within the capacity tier.
- Missing, invalid or expired weekly samples start behind valid samples. After one minute in the eligible ranking pool, each unsampled Claude or Codex credential gets a normal request as a probe, including on mixed-provider request paths, oldest due first, at most once per minute per credential and model family (Fable versus other models). With N due credentials and continuing traffic, all get an attempt within the next N selections. No traffic means no probe; a response without quota headers cannot create a sample. Unsupported providers keep fill-first order.
- Session affinity retains a healthy bound credential even when another credential has an earlier weekly reset. A five-hour cap or weekly limit moves the binding when a better capacity tier is available; model exclusion, quota or auth failures also trigger normal use-or-lose ranking and rebinding, including with `session-affinity-rebind-on: quota`. Once the original credential recovers from those conditions, the session stays on its current healthy credential; it can move back only at a natural boundary (a new or expired session binding, or another required re-rank). A recoverable transient cooldown after a 5xx or network error instead fails over without rebinding, both on retries and on subsequent requests during the cooldown, provided the bound credential is otherwise eligible and has room in both windows. After that cooldown expires, the session returns to its original credential. Weekly ranking and unsampled probes run only at selection boundaries, not on healthy affinity hits; the bounded probe guarantee applies to fallback selections, not every request.

### Credential end dates

A credential's subscription end is stored in its auth file as `fleet_ends_at` (RFC3339 UTC) with `fleet_ends_at_source` (`manual`, `claude-anniversary`, `codex-api` or `plan-ended`) and, after a Claude cancel, `fleet_cancelled_at`. All three survive token refresh, re-save and restart; the source and cancel marker are read-only. Writes go through `PATCH /v8/management/credentials/fields`, one of these per request:

```sh
curl -X PATCH -H "Authorization: Bearer $MANAGEMENT_KEY" -d '{"name":"claude-a.json","fleet_ends_at":"2026-12-12T23:00:00Z"}' http://host:8317/v8/management/credentials/fields
curl -X PATCH -H "Authorization: Bearer $MANAGEMENT_KEY" -d '{"name":"claude-a.json","fleet_ends_at":null}' http://host:8317/v8/management/credentials/fields
curl -X PATCH -H "Authorization: Bearer $MANAGEMENT_KEY" -d '{"name":"claude-a.json","fleet_cancelled":true}' http://host:8317/v8/management/credentials/fields
curl -X PATCH -H "Authorization: Bearer $MANAGEMENT_KEY" -d '{"name":"claude-a.json","fleet_end_action":"next_period"}' http://host:8317/v8/management/credentials/fields
```

- `fleet_ends_at` sets a manual end (any RFC3339 offset, stored as UTC seconds; an unparsable value answers `400`); `null` or `"fleet_cancelled":false` clears the end, its source and the cancel marker.
- `"fleet_cancelled":true` (Claude) ends the credential at the next monthly anniversary of the profile's `subscription_created_at` strictly after now: same day of month and UTC time of day, a day the month lacks becoming its last day. The anchor comes from the latest profile sample, fetched on the spot when there is none; without one the request answers `400 {"error":"no_billing_anchor"}` and changes nothing. A later sample with a different anchor moves the end to the new anchor's nearest anniversary.
- `"fleet_end_action":"next_period"` moves a manual end one month later (same day and time, clamped to the month's last day) and a billing-anniversary end to the following anniversary; other ends answer `400`.

The proxy samples each enabled Claude credential's OAuth profile (`/api/oauth/profile`, through the login control-plane client) and each enabled Codex credential's `/backend-api/subscriptions`: staggered at startup, then every 6 hours, hourly when the end is within 48 hours or overdue. Samples stay in memory only and send no inference request; a failed or non-200 sample changes nothing.

On the same schedule the proxy reads the reset grant status of each enabled Claude OAuth credential that has not ended (`GET /api/oauth/usage?cedar_ember=1&skip_spend=1`, with the credential's own token and proxy, the request the management panel sends). These reads never redeem a grant; only `auto-redeem-expiring-resets` (see Use-or-lose routing) does, and while it is on the proxy also wakes for a grant that nears its end instead of waiting for the next sample. A grant is usable when it has resets left, is not paused, has started and has not ended, judged by its own `resets_left`, `paused`, `starts_at` and `ends_at` at read time. A malformed block (an unknown field type, a bad timestamp, a duplicate grant id) rejects the whole read; unknown `clears` windows are dropped. A failed read keeps the last good sample and is retried an hour later; an answer without a grant block keeps the last sample and the normal schedule. Neither tokens nor response bodies are logged.

- A sample that shows no active paid plan (Claude: `subscription_status` is not `active`, or the organization is not Max, Pro or Team and the account has neither flag; Codex: `is_active` or `entitlement.has_active_subscription` is false) ends the credential at the sample time unless an earlier end is set, with source `plan-ended`. Missing fields count as unknown, never as inactive. The transition is logged with the observed subscription fields only.
- Codex: `entitlement.cancels_at`, otherwise `active_until` (or `entitlement.expires_at`) when `will_renew` is false, becomes the end with source `codex-api`; once the provider reports `will_renew` true with no `cancels_at`, a `codex-api` end is cleared. A manual end is never overwritten by this rule.

End states: `none`; `scheduled` (end in the future); `overdue` (a manual or billing-anniversary end has passed, and no sample taken after it shows the plan gone); `ended` (a `codex-api` or `plan-ended` end has passed, or a sample after the end shows no active paid plan). Only `ended` credentials are never selected, never quota-sampled and do not keep a model listed in `/v1/models` or the limits `models` list; they count as absent, so a model whose remaining credentials are only quota-cooled stays listed. `overdue` credentials keep routing and keep their drain priority.

`GET /v8/management/credentials` lists `fleet_end_state`, `fleet_end_warnings` (`[{"code":"provider_renews"}]` for a manual end on a subscription the provider says renews, `[{"code":"grace_period","until":"…"}]` while a payment grace period runs), `fleet_billing_anchor` and `fleet_end_checked_at` (last successful provider sample) when known, and, for credentials with an end, `fleet_ends_at`, `fleet_ends_at_source`, `fleet_cancelled_at` and `fleet_ended` (true only in state `ended`). `fleet_reset_grants` is the same object as `reset_grants` in `/v1/fleet/limits`.

### Key-issuer credentials

`access.key-issuer-keys` entries (same shape as `api-keys`) may only list, create and revoke client keys; every other management endpoint answers `403`.

Issuer keys are read at startup only: the config watcher does not reload `access.key-issuer-keys`, so adding, rotating or removing one needs a service restart (`systemctl --user restart cliproxyapi`). Client keys created through the issuer take effect without a restart.

```yaml
access:
  key-issuer-keys:
    - key: "<issuer-key>"
      name: orchestrator
```

```sh
# create (the client key is returned once)
curl -X POST -H "X-Management-Key: $ISSUER" -H 'Content-Type: application/json' \
  -d '{"name":"worker-01","models":["gpt-*"],"ttl":"720h"}' \
  http://host:8317/v8/management/issued-keys
# list (no key material)
curl -H "X-Management-Key: $ISSUER" http://host:8317/v8/management/issued-keys
# revoke
curl -X DELETE -H "X-Management-Key: $ISSUER" http://host:8317/v8/management/issued-keys/worker-01
```

Issued keys are stored in `access.api-keys` with `issued-by`, `created-at` and optional `expires-at`; expired keys stop authenticating.

### Credential health phone alerts

Home Assistant can turn the fork's credential-health webhook into a phone notification. Add this top-level block to `config.yaml` (also present in `config.example.yaml`):

```yaml
fleet-alerts:
  webhook-url: "" # e.g. http://<home-assistant-lan-ip>:8123/api/webhook/<id>
  stuck-after: 1h
  check-interval: 1m
```

An empty `webhook-url` disables the feature completely: no worker, hook or HTTP requests. With a URL configured, omitted durations default to `1h` and `1m`; explicit durations must be positive. These settings are read **at startup only**; restart the proxy after changing them. The worker and its auto-disable hook share a service lifetime rather than being replaced by the configuration watcher.

The worker checks every provider. Credential-wide cooldowns (including `credential_quota`), terminal authorization failures and credential-level error states count as unhealthy. A cooldown's expiry makes it healthy again unless a separate credential-level error remains. Model-only restrictions, even an aggregated error from `claude-fable-*`, do not count. Credentials manually disabled through the management API do not alert.

Events are sent once per observed transition:

- `credential_disabled`: immediately when the fork auto-disables a credential after an organization OAuth refusal; delivery runs in the background, never on the request path.
- `credential_unhealthy`: after continuously observing credential-level unavailability for `stuck-after`, including credentials already reported as auto-disabled.
- `credential_recovered`: once a previously reported credential is available again (re-enabling an auto-disabled credential also permits recovery).

Every event is an HTTP `POST` to `webhook-url` with `Content-Type: application/json` and exactly these fields:

```json
{
  "event": "credential_unhealthy",
  "provider": "claude",
  "account": "user@example.com",
  "auth_file": "claude-xxxx-user@example.com.json",
  "reason": "credential_quota",
  "status_message": "Credential quota is exhausted",
  "since": "2026-11-04T10:00:00Z",
  "retry_at": "2026-11-04T14:00:00Z",
  "proxy_version": "dev"
}
```

`event` is `credential_unhealthy`, `credential_disabled` or `credential_recovered`. `provider` is the provider identifier, `account` is the credential email or label (falling back to its auth filename), and `auth_file` is only the basename. `reason` is a short machine code such as `credential_quota`, `oauth_refused`, `payment_required`, `unauthorized` or `recovered`. `status_message` is a safe, fixed human-readable summary, never a raw upstream error, and is at most 300 characters. `since` is the RFC3339 start of the observed unhealthy episode; recovery retains that timestamp. `retry_at` is RFC3339 or an empty string. `proxy_version` is the binary's build version. Tokens, keys, cookies and raw auth content are never included.

Requests have a 10-second timeout and do not follow redirects. Non-2xx responses and transport failures log a warning without exposing the webhook URL or response body, then retry on the next check tick. Pending transitions remain ordered per credential, and a successful event is not repeated while its state holds. Delivery is at-least-once after ambiguous network failures, so the receiver should tolerate duplicates. Observation, deduplication and pending deliveries are in memory and reset on restart; an auto-disabled credential loaded from disk without the runtime auto-disable event cannot be distinguished from manual disablement and is not reported. Configure alerts before the auto-disable happens. The Home Assistant receiver and phone-notification automation are configured separately.

### Own limits

`GET /v1/fleet/limits` lets a client read its own remaining quota with its own client key (the same `Authorization: Bearer` / `x-api-key` forms `/v1/models` accepts). Management and issuer keys are refused with `401`, and so is a request without a client key even when no client keys are configured (other routes stay open in that case). The answer is built from in-memory state only (credentials, stored quota headers, cooldowns, config); it never calls an upstream.

```sh
curl -H "Authorization: Bearer $CLIENT_KEY" http://host:8317/v1/fleet/limits
```

```json
{
  "object": "fleet.limits",
  "generated_at": "2026-11-03T20:00:00Z",
  "proxy_version": "8.1.0",
  "client": {"name": "m1"},
  "models": [{"id": "claude-opus-5-5", "providers": ["claude"]}],
  "exclusions": [
    {"pattern": "claude-fable-*", "provider": "claude", "source": "oauth-excluded-models", "until": "2026-11-08T16:00:00Z", "until_source": "quota_reset"},
    {"pattern": "claude-fable-*", "provider": null, "source": "key-policy", "until": null, "until_source": null}
  ],
  "credentials": [{
    "label": "claude-6cc0eb0c", "provider": "claude", "plan": null, "state": "active", "ends_at": null, "end_state": "none", "ends_at_source": null, "end_warnings": [],
    "bars": [
      {"id": "weekly_all", "percent": 64, "status": "allowed", "resets_at": "2026-11-08T16:00:00Z", "sampled_at": "2026-11-03T19:00:00Z", "reset_passed": false},
      {"id": "weekly_fable", "percent": 100, "status": "rejected", "resets_at": "2026-11-08T16:00:00Z", "sampled_at": "2026-11-03T18:00:00Z", "reset_passed": false}
    ],
    "cooldowns": [{"scope": "model", "model": "claude-fable-5-1", "reason": "quota", "until": "2026-11-08T16:00:30Z", "http_status": 429}]
  }],
  "summary": {"claude": {"usable_credentials": 1, "bars": {
    "weekly_all": {"percent": 64, "resets_at": "2026-11-08T16:00:00Z"},
    "weekly_fable": {"percent": 100, "resets_at": "2026-11-08T16:00:00Z"},
    "session_5h": {"percent": 0, "resets_at": null}
  }}}
}
```

- `models` is exactly what `/v1/models` lists for the key; `credentials` only lists credentials the key may use. `label` is the provider plus an opaque id (keyed by the management secret, random per process without one); it never contains an e-mail, account id or file name.
- `state` is `ended` (end state `ended`, see Credential end dates), `disabled`, `cooldown` (credential-wide cooldown in force), `error` or `active`. `ends_at` is the credential's end date (RFC3339 UTC) or `null`, with `end_state`, `ends_at_source` and `end_warnings` as in the management list. `reset_grants` is `{"weekly": <int>, "total": <int>, "expires_at": <RFC3339 or null>, "sampled_at": <RFC3339>}`: `weekly` counts the resets left on usable grants that clear the all-models weekly window (`seven_day`), `total` the resets left on all usable grants, `expires_at` is the earliest end among the usable weekly grants (`null` when none has one). The key is absent for providers without grants, before the first successful grant sample and when that sample is older than 24 hours; absent means unknown, not zero. `cooldowns` are the timers still in force, as in management `auth-files`, minus model cooldowns of models the key may not use.
- Claude bars: `weekly_all` (`anthropic-ratelimit-unified-7d-*`), `weekly_fable` (`-7d_oi-*`, only sent with Fable responses), `session_5h` (only when the plan sends `-5h-*`; Ultra does not). Codex bars come from the primary and secondary windows (`10080` minutes is `weekly_all`, `300` is `session_5h`, others `window_<minutes>m`); Codex also gets `plan` and `credits`. Each bar uses the freshest stored response carrying it; `reset_passed` means the window rolled over since that sample.
- `summary` is per provider over usable credentials (not ended, not disabled, no credential-wide cooldown): the lowest `percent` per bar, a rolled-over bar counting as `0`. For `session_5h` only, a credential with stored quota headers but no 5h window (Ultra) counts as `0`, since its plan has no 5h cap; a credential with no stored headers yet is left out of every bar, so `weekly_all` and `weekly_fable` only come from credentials that sent that window.
- Stored quota headers live in memory only and are empty after a restart until the next upstream response; cooldowns survive a restart only with `save-cooldown-status: true`.

### Excluded models

A model matching `oauth-excluded-models` answers `403` instead of `400 unknown provider`, without `Retry-After`:

```json
{"error":{"type":"model_excluded","code":"model_excluded","param":"model","message":"model claude-fable-5-1 is excluded on this proxy until 2026-11-08T16:00:00Z (oauth-excluded-models, provider claude); pick another model","until":"2026-11-08T16:00:00Z"}}
```

`/v1/messages` gets `{"type":"error","error":{"type":"model_excluded","message":"...","until":"..."}}`. `until` is `null` (and the message says "until further notice") when no end is known. A key-policy exclusion still answers `403 model_not_allowed`.

`until` comes from, in order: the optional `oauth-excluded-models-until` config entry (informational only, never adds or lifts an exclusion; hot-reloaded; past times are ignored), the latest future reset among the rejected quota windows stored for a matching model (Claude `7d_oi`, `7d`, `5h` or unified status `rejected`; Codex primary/secondary windows at `100` percent, or every window when only the limit-reached flag is set), the latest cooldown of a matching model.

```yaml
oauth-excluded-models:
  claude: [claude-fable-5-1, claude-fable-*]
oauth-excluded-models-until:
  claude:
    claude-fable-*: "2026-11-08T16:00:00Z"
```

### Claude Code compaction on Codex

A `/v1/messages` request is a Claude Code compaction only when the only text in its last user message, apart from system reminders and after any tool results, is Claude Code's compaction prompt. Every other request keeps its model and payload.

| Requested model | Compaction runs on | Why |
| --- | --- | --- |
| `gpt-6.3-astra`, `gpt-6-astra` | `gpt-6.1-sol` with `reasoning.effort` `medium` | Astra can stall a compaction until the 900-second Codex stream cut, after which Claude Code retries. Sol uses the same ChatGPT credentials. On 2026-12-19 cold 150k to 346k input-token compactions at `high` took 252 s to 403 s and hit Claude Code's 300-second client timeout (HTTP 499), while the fleet benchmark measured `medium` at the same 20/20 fact recall as `high` and faster. |
| `claude-fable-*` | the requested Fable model | The Anthropic prompt cache is per model, so switching reads the whole history cold: at 120k tokens a warm Fable read costs about $0.18 and a cold read on another Claude model $0.56 to $1.04. |
| `gemini-4-neon` | Neon | Runs through Antigravity ACP, outside this proxy. |
| any other model | the requested model | |

The Claude handler reroutes before credential selection, and only when the client key may use both the requested and the target model and a provider serves the target; otherwise the compaction stays on the requested model. The rerouted request drops `tools` and `tool_choice`. Key policy, credential selection, cooldowns, session affinity and usage records (`model` `gpt-6.1-sol`, `reasoning_effort` `medium`) all use the target model, so later turns of the session keep their own credential. `count_tokens` is not rerouted. On every Codex model a compaction's reasoning effort above `medium` (`high`, `xhigh`, `max` or an unknown value) is lowered to `medium`, and the executor adds no tools to a compaction that has none.

### Build

Run `scripts/fleet/build.sh <dist root>` from a clean fleet checkout. The default output root is `dist`. The script verifies the upstream base, builds the Linux amd64 binary at `<dist root>/fleet-<8hex>/cli-proxy-api`, and prints its path and SHA-256 only after confirming that its embedded revision is `HEAD` and `vcs.modified=false`. `--print` shows the build command without running Go.

### Deploy

Push the candidate commit to `carry/v<tag>` (for example, `carry/v8.1.8`), deploy that commit, then update `fleet`. The candidate must be reachable from `origin/fleet`, `origin/fleet-on-v*` or `origin/carry/v*` after the guard fetches; there is no override for an unkept candidate.

`scripts/fleet/deploy.sh <host> <linux-binary> [client-key]` copies the binary into `~/cliproxyapi/<version>/`, switches the `~/cliproxyapi/cli-proxy-api` symlink, restarts the `cliproxyapi` user unit and checks `/v1/models` with and without a key. `scripts/fleet/rollback.sh <host> [version]` switches back (default `8.0.39`).

Both deploy clients require Go and Git, exactly one `vcs.revision` in the new binary, and no `vcs.modified=true`. Put the binary in `fleet-<8hex>`, where `<8hex>` is the first eight lowercase hex digits of its revision. Both inspect, hash and upload the same artifact snapshot from a private directory, then remove it on exit. The receiving side checks the upload against that SHA-256 digest before switching; direct deploys use a different remote staging path for each invocation. `deploy.sh` reads the running revision over SSH from the active binary or, if unavailable, its `COMMIT` file; it refuses if they disagree. It does not make a pre-deploy proxy request. `gate-deploy.sh` reads `commit=` from the gate's status. A deploy writes the new SHA to the version's `COMMIT` file.

The **series guard** runs before upload, from the script's checkout (or `CLIPROXY_REPO` if the script is copied outside a repository). It checks the `upstream` URL, fetches upstream `main` and release tags without replacing moved tags, and refreshes `origin/fleet`, `origin/fleet-on-v*` and `origin/carry/v*`. `scripts/fleet/verify-series.sh` requires a clean worktree and a linear series on an upstream `vX.Y.Z` release tag with unique, exact GitMoji feature subjects and any fixups targeting earlier features. It checks the series shape before confirming the base tag's commit against the live `upstream` URL. The canonical URL is `https://github.com/router-for-me/CLIProxyAPI.git`; the verifier and guard warn on stderr when `FLEET_UPSTREAM_URL` selects a different URL for a fixture. `--print` lists the base, features and fixups; `--commit-only` skips only the worktree check.

| Refusal | Cause | `DEPLOY_ALLOW_DROPPING_RUNNING` for one invocation |
| --- | --- | --- |
| Upstream, fetch or new series | Wrong or unreachable upstream, failed fetch, unpublished or moved base tag, invalid new series or dirty checkout | No |
| R1: unidentified running build | No running SHA available | `unidentified` |
| R2: unknown running commit | Running SHA is still unknown after a direct fetch from `origin` | Full running SHA |
| R3: unkept running commit | No `origin/fleet`, `origin/fleet-on-v*` or `origin/carry/v*` ref contains it; the guard still checks a readable running series after an override | Full running SHA |
| R4: invalid running series | The running SHA does not verify as a fleet series, e.g. it contains a merge above its base | Full running SHA; not for malformed verifier output or upstream failures |
| R5: invalid retirements | Non-text manifest, malformed retirement line or rename target absent from the candidate features | No |
| R6: dropped features | The candidate omits a running feature that is not retired; the guard lists up to 20 | Full running SHA; the warning still lists drops |
| R7: older base | The candidate's release tag is older than the running release tag; use `--rollback` | No; a matching override logs the downgrade but still refuses it |

The guard compares feature subjects, not fleet commit ancestry. To retire or rename a feature, record its exact old subject in `scripts/fleet/retired-features.txt`, then a tab and a non-empty reason. For a rename, use `renamed to: <exact new subject>`. The guard reads the file from the candidate commit. Fixups count toward their target feature.

For a deliberately accepted running-build refusal, set `DEPLOY_ALLOW_DROPPING_RUNNING` to the full running SHA (or `unidentified` for R1) for **one invocation**. The refusal prints the exact assignment to use. With a matching override, eligible refusals become warnings and checks continue; if the running series is unreadable, there is no running base or feature list to compare. A mismatched value is refused, including after the running commit changes. Rollback does not use this guard. The guard protects against client and automation mistakes; it is not a server-side access boundary.

### Deploy gate (same-host deploys without a shell)

`scripts/fleet/deploy-gate.sh` is an SSH forced command for the proxy account. It lets one key choose which proxy binary runs and nothing else: no shell, no scp/sftp, no access to `~/.cli-proxy-api`, `config.yaml`, `~/.ssh` or anything outside `~/cliproxyapi`. It reads only `HOME` and `PATH` from its environment and accepts exactly three commands, each field checked against an exact pattern:

- `status`: prints `active=`, `binary=`, `version=`, `commit=` (the version's `COMMIT` file, or `unidentified`) and `previous=` (`.previous-binary`).
- `deploy <fleet-8hex> <sha256> <40-hex commit>`: the commit must start with the version's 8 hex. The binary comes on stdin (at most 256 MiB, within 300 s, so a stalled upload cannot hold the lock) and must match the sha256 and start with the ELF magic. A version directory is immutable: an existing `cli-proxy-api` with a different sha256 or a `COMMIT` with a different commit is refused, an identical one is reused. The gate writes `COMMIT`, records the replaced target in `.previous-binary`, switches the symlink, restarts `cliproxyapi`, and within 30 s expects `systemctl --user is-active` to say `active` and a keyless `GET http://127.0.0.1:8317/v1/models` to answer 401 (only `is-active` when `curl` is missing). On failure it switches back, restarts and exits 3 with `deploy failed, rolled back to <previous>`.
- `rollback`: switches to `.previous-binary` (any executable `~/cliproxyapi/<dir>/cli-proxy-api`) and stores the replaced target there, so two rollbacks toggle back; the same health check applies, and a failed one restores the replaced binary and exits 3.

Anything else prints `refused: <reason>` and exits 1 without touching files. Calls are serialised with `flock` on `~/cliproxyapi/.deploy-gate.lock`, and each call appends one line (UTC time, verb, validated fields, result) to `~/cliproxyapi/deploy-gate.log`; a refused command is logged only as its first 160 characters with everything outside `[a-z0-9 -]` turned into `?`. The gate ignores SIGPIPE and SIGHUP, so a client that disconnects mid-deploy cannot stop the health check or the automatic rollback.

Install once, as the proxy account (`chomamateusz-agent--proxy`, which needs lingering enabled so `/run/user/<uid>` exists for `systemctl --user`):

1. `install -m 0755 scripts/fleet/deploy-gate.sh ~/cliproxyapi/deploy-gate.sh` from a reviewed checkout.
2. Append this line to `~/.ssh/authorized_keys`, with the orchestrator's `~/.ssh/proxy-deploy_ed25519.pub` in place of the placeholder:

   ```
   from="127.0.0.1,::1",restrict,command="/home/chomamateusz-agent--proxy/cliproxyapi/deploy-gate.sh" ssh-ed25519 <orchestrator public key> orchestrator-proxy-deploy-gate
   ```

3. As the orchestrator account, accept the host key once (`ssh-keyscan 127.0.0.1 >> ~/.ssh/known_hosts`, after checking the fingerprint), because the client runs with `BatchMode=yes`; then `scripts/fleet/gate-deploy.sh --status` must print the five fields.

Client usage, from the orchestrator account:

- `scripts/fleet/gate-deploy.sh <path>/fleet-<8hex>/cli-proxy-api` requires the directory name to match the first eight hex digits of the revision. After the build and series checks pass, it reads the gate status again immediately before uploading and refuses if the running commit changed. After the upload it prints the gate status and exits with the gate's code (3 after an automatic rollback).
- `scripts/fleet/gate-deploy.sh --preflight <binary>` runs the same checks without uploading. Success prints `preflight ok new=<sha> running=<sha> base=<tag> features=<n> upstream=<canonical or fixture URL>`.
- `scripts/fleet/gate-deploy.sh --status` prints the gate status after rejecting NUL bytes and carriage returns. `--rollback` passes straight through.
- `GATE_KEY` (default `~/.ssh/proxy-deploy_ed25519`) and `GATE_HOST` (default `chomamateusz-agent--proxy@127.0.0.1`) select the key and the account.

#### Known limits

- The publication lookup honors the Git account's `insteadOf` URL rewrites, including a rewrite to a mirror.
- `origin` must have a `fleet` branch. Fetching that exact branch fails if it is absent, even if a carry ref contains the candidate.
- The client recheck narrows but does not close the interval in which another deploy could switch the running build. Do not run concurrent deploys. Closing the interval would require a gate reinstall with a protocol that compares the expected running commit under the server lock.
- Use a private or sticky temp parent for `TMPDIR`; a private snapshot directory cannot protect its own name in a shared writable parent that is not sticky.

The server-gate tests run the Linux gate with fixture binaries, a stubbed `systemctl`, and real file locking and timeouts. On macOS, put Bash 4.4+, GNU coreutils and `flock` on `PATH` before running `bash scripts/fleet/deploy_gate_test.sh`. The test driver and deploy clients also run under Bash 3.2; the newer Bash is for the Linux gate itself.

## Usage Statistics

Since v6.10.0, CLIProxyAPI and [CPAMC](https://github.com/router-for-me/Cli-Proxy-API-Management-Center) no longer ship built-in usage statistics. If you need usage statistics, use:

### [CPA Usage Keeper](https://github.com/Willxup/cpa-usage-keeper)

Standalone persistence and visualization service for CLIProxyAPI, with periodic data sync, SQLite storage, aggregate APIs, and a built-in dashboard for usage and statistics.

### [CPA-Manager-Plus](https://github.com/seakee/CPA-Manager-Plus)

A self-hosted CLIProxyAPI management console and observability dashboard, available as a lightweight drop-in panel or a full Manager Server with persistent analytics. Manage OAuth credentials, AI providers, client API keys, model aliases, plugins, and CPA settings in one interface. SQLite-backed request history enables live monitoring, failure diagnosis, and token, latency, and estimated-cost breakdowns by model, provider, account, key, and channel. Supports editable model prices and one-click price sync, alongside Codex and xAI quota checks, reset information, account-health inspection, and controlled recovery actions. Deploy via Docker or cross-platform native packages, with data stored locally.

### [Oh-My-CPA](https://github.com/WizisCool/oh-my-cpa)

Web console for CLIProxyAPI v8+, built on `shadcn/ui` with a modern UI/UX, fluid motion, and desktop and mobile layouts. Centralizes providers, OAuth, visual routing, and built-in plugins, with comprehensive request records (latency, TTFT, tokens, diagnostics, and model substitutions), live routing, multi-dimensional pricing analytics, quota window warmup and forecasting, and Agent/MCP tools. Protected by AES-GCM encryption and automatic config backups, supporting direct binary runs, Docker deployment, and one-click OMC/CPA updates.

## SDK Docs

- Usage: [docs/sdk-usage.md](docs/sdk-usage.md)
- Advanced (executors & translators): [docs/sdk-advanced.md](docs/sdk-advanced.md)
- Access: [docs/sdk-access.md](docs/sdk-access.md)
- Watcher: [docs/sdk-watcher.md](docs/sdk-watcher.md)
- Custom Provider Example: `examples/custom-provider`

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Who is with us?

Those projects are based on CLIProxyAPI:

### [vibeproxy](https://github.com/automazeio/vibeproxy)

Native macOS menu bar app to use your Claude Code & ChatGPT subscriptions with AI coding tools - no API keys needed

### [Subtitle Translator](https://github.com/VjayC/SRT-Subtitle-Translator-Validator)

A cross-platform desktop and web app to translate and validate SRT subtitles using your existing LLM subscriptions (Gemini, ChatGPT, Claude, etc.) via CLIProxyAPI - no API keys needed.

### [CCS (Claude Code Switch)](https://github.com/kaitranntt/ccs)

CLI wrapper for instant switching between multiple Claude accounts and alternative models (Gemini, Codex, Antigravity) via CLIProxyAPI OAuth - no API keys needed

### [Quotio](https://github.com/nguyenphutrong/quotio)

Native macOS menu bar app that unifies Claude, Gemini, OpenAI, and Antigravity subscriptions with real-time quota tracking and smart auto-failover for AI coding tools like Claude Code, OpenCode, and Droid - no API keys needed.

### [ProxyPilot](https://github.com/Finesssee/ProxyPilot)

Windows-native CLIProxyAPI fork with TUI, system tray, and multi-provider OAuth for AI coding tools - no API keys needed.

### [CPA-XXX Panel](https://github.com/ferretgeek/CPA-X)

A lightweight web admin panel for CLIProxyAPI with health checks, resource monitoring, real-time logs, auto-update, request statistics and pricing display. Supports one-click installation and systemd service.

### [CLIProxyAPI Tray](https://github.com/kitephp/CLIProxyAPI_Tray)

A Windows tray application implemented using PowerShell scripts, without relying on any third-party libraries. The main features include: automatic creation of shortcuts, silent running, password management, channel switching (Main / Plus), and automatic downloading and updating.

### [霖君](https://github.com/wangdabaoqq/LinJun)

霖君 is a cross-platform desktop application for managing AI programming assistants, supporting macOS, Windows, and Linux systems. Unified management of Claude Code, Gemini, OpenAI Codex, and other AI coding tools, with local proxy for multi-account quota tracking and one-click configuration.

### [CLIProxyAPI Dashboard](https://github.com/itsmylife44/cliproxyapi-dashboard)

A modern web-based management dashboard for CLIProxyAPI built with Next.js, React, and PostgreSQL. Features real-time log streaming, structured configuration editing, API key management, OAuth provider integration for Claude/Gemini/Codex, usage analytics, container management, and config sync with OpenCode via companion plugin - no manual YAML editing needed.

### [All API Hub](https://github.com/qixing-jk/all-api-hub)

Browser extension for one-stop management of New API-compatible relay site accounts, featuring balance and usage dashboards, auto check-in, one-click key export to common apps, in-page API availability testing, and channel/model sync and redirection. It integrates with CLIProxyAPI through the Management API for one-click provider import and config sync.

### [Shadow AI](https://github.com/HEUDavid/shadow-ai)

Shadow AI is an AI assistant tool designed specifically for restricted environments. It provides a stealthy operation
mode without windows or traces, and enables cross-device AI Q&A interaction and control via the local area network (
LAN). Essentially, it is an automated collaboration layer of "screen/audio capture + AI inference + low-friction delivery",
helping users to immersively use AI assistants across applications on controlled devices or in restricted environments.

### [ProxyPal](https://github.com/buddingnewinsights/proxypal)

Cross-platform desktop app (macOS, Windows, Linux) wrapping CLIProxyAPI with a native GUI. Connects Claude, ChatGPT, Gemini, GitHub Copilot, and custom OpenAI-compatible endpoints with usage analytics, request monitoring, and auto-configuration for popular coding tools - no API keys needed.

### [CLIProxyAPI Quota Inspector](https://github.com/AllenReder/CLIProxyAPI-Quota-Inspector)

Ready-to-use cross-platform quota inspector for CLIProxyAPI, supporting per-account codex 5h/7d quota windows, plan-based sorting, status coloring, and multi-account summary analytics.

### [CLIProxy Pool Watch](https://github.com/murasame612/CLIProxyPoolWidget)

Native macOS SwiftUI app for monitoring ChatGPT/Codex account quotas in CLIProxyAPI pools. Displays account availability, Plus-base capacity, 5-hour and weekly quota bars, plan weights, and restore forecasts through the Management API.

### [Panopticon](https://github.com/eltmon/panopticon-cli)

Multi-agent orchestration for AI coding assistants. Runs CLIProxyAPI as a local sidecar so its agents can drive GPT models through a ChatGPT subscription, pointing Claude Code at an Anthropic-compatible endpoint with no OpenAI API key required.

### [Tunnel Agent](https://github.com/Villoh/tunnel-agent)

Windows desktop UI that manages CLIProxyAPI and Perplexity WebUI Scraper from a single interface, inspired by Quotio and VibeProxy. Connect OAuth providers (Claude, Gemini, Codex, Kimi, Antigravity), custom API keys, and Perplexity session accounts, then point any coding agent at the local endpoint.

### [Quotio Desktop](https://github.com/xiaocoss/quotio-desktop)

Cross-platform (Tauri) port of Quotio for Windows, macOS and Linux. Manages a pool of AI accounts (Codex, Claude Code, GitHub Copilot, Gemini, Antigravity, Kiro, Cursor, Trae, GLM) through CLIProxyAPI, with per-account 5-hour/weekly quota bars, Codex rate-limit reset credits with one-click reset, smart scheduling, usage statistics, and multi-instance Codex — no API keys needed.

### [Universal Chat Provider](https://github.com/maxdewald/vscode-universal-chat-provider)

VS Code extension that brings your Claude, ChatGPT/Codex, Antigravity, Grok, and Kimi subscriptions into GitHub Copilot Chat as native language models — and can power your Git commit messages, chat titles, and summaries too. Runs CLIProxyAPI in a fully managed background lifecycle (download, verify, supervise) shared across all windows, so it's zero-setup. No API keys needed, just OAuth.

### [CPA-Tray-Powershell](https://github.com/ztzpro/CPA-Tray-Powershell.git)

A PowerShell-based Windows system tray launcher for CLIProxyAPI. It supports running in the background without a console window, opening the management page, keeping the backend running after the management window closes, and reopening the page from the tray. It also supports checking for CLIProxyAPI updates on startup, SHA-256 verification with rollback, one-click CLIProxyAPI restart and update, PID-validated process management, and safe service shutdown.

### [Grok Search MCP](https://github.com/MapleMapleCat/Grok_Search_Mcp)

An HTTP-only Model Context Protocol server that uses a CLIProxyAPI deployment to provide Grok-powered real-time web search, X/Twitter search, and model discovery to MCP clients. It adds MCP transport, client API-key management, quotas, usage tracking, and a web administration panel.

### [AIUsage](https://github.com/sylearn/AIUsage)

Native macOS SwiftUI dashboard for AI subscriptions and coding proxies. It manages official CLIProxyAPI releases end to end (download, verify, supervise, update, and roll back), unifies OAuth accounts and live models, and connects one gateway to Codex, Claude Code/Science, OpenCode, or OpenAI/Anthropic/Gemini clients, with optional LAN access.

### [Claude Dialects](https://github.com/stefandevo/claude-dialects)

Run multiple native-feeling Claude Code commands, each powered by a different model (Codex, GLM, Kimi, Gemini, Grok, MiniMax, DeepSeek, Cursor, Copilot, Claude). Every dialect launches the real Claude Code interface with its own isolated config, history, ports, and an embedded CLIProxyAPI instance linked through the Go SDK — no separate proxy install. macOS only. Learn more at [claude-dialects.cc](https://claude-dialects.cc/).

### [WebBrain](https://github.com/webbrain-one/webbrain)

Browser agent that can connect to CLIProxyAPI's local OpenAI-compatible endpoint as a model provider. See WebBrain's independent [setup, security, and account-risk guide](https://webbrain.one/docs/easy-cli-proxy/) for using CLIProxyAPI through EasyCLIProxyAPI.

### [Infinitus](https://github.com/deathemperor/infinitus)

Native macOS menu bar app that runs a fleet of Claude accounts through CLIProxyAPI's Management API (claude-swap and 9Router too): 5h / 7d / per-model quota gauges, switch / hold / star from the popup, a run-rate forecast of when each window runs out, and an iPhone companion that mirrors it all - no API keys needed.

### [PiCloud](https://github.com/cookerpapa/pi-cloud)

Self-hosted coding-agent platform built on the Pi SDK, with a web UI, concurrent subagents, and CubeSandbox KVM workspaces. Uses CLIProxyAPI as its provider gateway, keeping provider credentials outside the guest workspaces.

### [cc-status-line](https://github.com/kinka/cc-status-line)

Claude Code status line for CLIProxyAPI: per-account Codex / Grok / Antigravity / Claude quotas (5h / 7d / weekly) and reset countdown for the current instance. Picks the CPA instance from `ANTHROPIC_BASE_URL` and reads quotas through the Management API.

### [CLIProxy Quota Tray](https://github.com/ZYHUO/CLIProxy-Quota-Tray)

Cross-platform Electron tray dashboard for CLIProxyAPI. Shows the real OAuth quota windows per account across ChatGPT/Codex, Claude, Gemini/Antigravity, Grok, Kimi and Cursor, estimates usage-queue cost, and tracks OpenAI/Claude service status. Dark terminal-style UI; runs on Windows and Linux.

### [panel4cliproxyapi](https://github.com/yaanlaan/panel4cliproxyapi)

A modern, responsive web dashboard and management console for CLIProxyAPI built with React and Tailwind CSS. Features multi-provider OAuth login with LAN redirect assistance, visual zero-YAML configuration, real-time traffic analytics charts, client API key management, core version checking & hot-reloading, and a live SSE streaming playground.

### [sub2api](https://github.com/PlaygrndLabs/sub2api)

A Cloudflare-based LLM gateway and proxy server: CLIProxyAPI deployed to Cloudflare Workers + Containers in one click. Logins and config persist in R2, the dashboard sits behind a password, and API calls are refused until a client API key exists.

### [Hermes CLIProxyAPI Provider](https://github.com/duu261/hermes-cliproxyapi-provider)

Model-provider plugin for [Hermes Agent](https://github.com/NousResearch/hermes-agent) that registers one Hermes provider per CLIProxyAPI provider, each on the wire its executor accepts (Anthropic Messages, Responses or Chat Completions), with context windows and reasoning levels read from CLIProxyAPI. Optional read-only Management API pass for exact provider grouping. A companion plugin adds a `/cpa` chat command for each pool's account health and, on request, each account's live quota. Listed in the [Hermes plugin catalog](https://hermes-agent.nousresearch.com/docs/plugins): `hermes plugins install cliproxyapi-provider` and `hermes plugins install cpa-status`.

### [Ebb](https://github.com/lucasnsaraujo/ebb)

Native macOS menu bar app for CLIProxyAPI pools. It shows how much of the pool's Claude, Codex and other providers' 5-hour and weekly limits is left and when it comes back, and sets each login's routing weight through the Management API so the accounts drain evenly.

### [Nia Live Demo](https://github.com/nia-teams/nia-live-demo)

Real-time full-duplex voice companion with a live, interactive SVG/HTML canvas. It combines two CLIProxyAPI capabilities: the Codex GPT-Live 1.1 media relay (`gpt-live-1-codex`, WebRTC + Sideband) for voice with instant barge-in, and `ultrafast` Responses (`gpt-6.1-sol` / `gpt-6-astra`) for drawing and editing the canvas while you talk.

### [Hyphantria](https://hyphantria.com)

Native macOS schematic and PCB design app with AI-assisted component creation, reference-design adoption, and joint placement and routing optimisation. Natively supports CLIProxyAPI for connecting its AI-assisted features to your AI providers.

> [!NOTE]  
> If you developed a project based on CLIProxyAPI, please open a PR to add it to this list.

## More choices

Those projects are ports of CLIProxyAPI or inspired by it:

### [9Router](https://github.com/decolua/9router)

A Next.js implementation inspired by CLIProxyAPI, easy to install and use, built from scratch with format translation (OpenAI/Claude/Gemini/Ollama), combo system with auto-fallback, multi-account management with exponential backoff, a Next.js web dashboard, and support for CLI tools (Cursor, Claude Code, Cline, RooCode) - no API keys needed.

### [OmniRoute](https://github.com/diegosouzapw/OmniRoute)

Never stop coding. Smart routing to FREE & low-cost AI models with automatic fallback.

OmniRoute is an AI gateway for multi-provider LLMs: an OpenAI-compatible endpoint with smart routing, load balancing, retries, and fallbacks. Add policies, rate limits, caching, and observability for reliable, cost-aware inference.

### [Codex Switch](https://github.com/9ycrooked/CodexSwitch)

This is a tool built with Tauri 2 + Vue 3 for managing multiple OpenAI Codex desktop accounts. Switch between saved ChatGPT/Codex certification profiles, check 5-hour and weekly quota usage in real time, verify token health, view active account details, and import or save auth.json files without manual copying.

### [cliproxy-rs](https://github.com/vayungodara/cliproxy-rs)

A Rust port of CLIProxyAPI that reads the same `config.yaml` and auth files and serves the same routes and v8 Management API, so you can switch between the two in either direction. Ships as a single binary with the management dashboard built in (per-account 5-hour and weekly quota view, account sign-in, client setup guides), and adds an opt-in `soonest-reset` routing strategy that spends the account whose weekly window resets first.

> [!NOTE]  
> If you have developed a port of CLIProxyAPI or a project inspired by it, please open a PR to add it to this list.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
