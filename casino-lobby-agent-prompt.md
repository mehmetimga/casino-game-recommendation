# 📄 casino-lobby-agent-prompt.md

## 0) Goal
Build a production-ready **Casino Lobby** mobile/web app (Flutter) that recommends games a player will likely enjoy:
- “Because you played…” (content similarity)
- “Players like you also played…” (same-type users / collaborative)
- Smart filters (jurisdiction, device, provider, language, age rating, availability)
- Persistent user profiles across sessions (guest → merge on login)
- Responsible-gaming controls (reality checks, cool-off, self-exclusion hooks)

Deliverables:
- **Go** service (HTTP/JSON) for recs + events
- **Qdrant** collections for `games` and `users`
- **SQL** schema for preferences & events
- **Flutter** lobby app (rows & detail pages) calling the API
- Seed/ETL script to index a small mock catalog

---

## 1) Tech stack & constraints
- Backend: **Go 1.22+**, `gin-gonic/gin`, standard library HTTP
- Vector store: **Qdrant** (self-hosted or Cloud)
- DB: **Postgres** (can run SQLite for local dev)
- Cache: **Redis** (optional but recommended)
- **Frontend: Flutter 3.x** (Android, iOS, Web, Desktop optional)
  - State management: Riverpod (preferred) or Provider
  - Routing: `go_router`
  - HTTP: `dio` (retry/interceptors)
  - Local storage: `shared_preferences` (guest `anon_id`, small caches)
  - UI: Material 3; support light/dark
- Auth: stub JWT (opaque `user_id`) + guest `anon_id` cookie-equivalent (stored locally)
- Containerize backend with **Docker**; provide `docker-compose.yml`
- Logging: JSON logs; metrics endpoints (Prometheus-ready)
- Config via env vars

---

## 2) Data model

### Qdrant Collections

**`games`**  
Named vectors:
- `text` (e.g., 384-D, cosine) — from title + description + features/tags
- _optional:_ `image` (512-D CLIP) — poster/icon embeddings
- _optional:_ `collab` (dim=N) — offline co-play embedding (can stub now)

Payload (filterable fields):
```json
{
  "game_id": "g_book_of_sun",
  "title": "Book of Sun",
  "provider": "Amatic",
  "mechanics": ["slots","book"],
  "feature_tags": ["free_spins","expanding_symbols"],
  "theme_tags": ["egyptian","adventure"],
  "volatility": "high",
  "rtp": 0.962,
  "devices": ["mobile","desktop"],
  "jurisdictions": ["NJ","PA","CO","ON","LATAM_TRIAL"],
  "languages": ["en","es","tr"],
  "age_rating": "18+",
  "release_date": "2023-11-03",
  "popularity": 0.73,
  "availability": {
    "countries": ["TR","DE","CA"],
    "start_at": "2023-10-01T00:00:00Z",
    "end_at": null
  }
}
```

**`users`** (optional cache of user profile vectors)  
Named vectors:
- `profile_text` (same dim as `games.text`)
- _optional:_ `profile_collab`
Payload:
```json
{ "user_id": "u_42", "last_updated": 1723600000 }
```

### Relational (Postgres)

```sql
create table users (
  user_id uuid primary key,
  created_at timestamptz default now()
);

create table user_prefs (
  user_id uuid primary key references users(user_id),
  languages text[] default '{en}',
  providers text[] default '{}',
  mechanics text[] default '{}',           -- e.g., slots, roulette, blackjack
  excluded_themes text[] default '{}',
  jurisdictions text[] default '{}',       -- server-enforced
  devices text[] default '{desktop,mobile}',
  max_age_rating text default '18+',
  discovery_bias int default 25,           -- 0..100 (more new/novel)
  popularity_weight int default 25,        -- 0..100 (crowd favorites)
  updated_at timestamptz default now()
);

-- Fact table (events)
create table user_events (
  user_id uuid not null,
  game_id text not null,
  event_type text not null,      -- open, spin, session_end, like, dislike, bounce_5s, fav_add, fav_remove
  value float default 1.0,       -- optional intensity (e.g., number of spins)
  ts timestamptz not null default now()
) partition by range (ts);
```

---

## 3) Signals → profile math

Weights (tune via A/B):
```
like         = +3
fav_add      = +2
session_end (≥3min) = +2
spin (≥10)   = +1
open & bounce_5s    = -2
dislike      = -3
decay(age_days)     = exp(-λ * age_days), λ ≈ 0.02
weight = signal_weight * decay
```

Maintain **per-user**:
- `sum_vec` (float[]), `sum_w` (float), `history_game_ids` (last 500)
- `profile_text = sum_vec / max(sum_w, ε)`
- Store in Redis (rolling) and checkpoint to Postgres JSONB
- Optionally upsert `users` vector in Qdrant every few minutes

---

## 4) Recommendation strategies

### A) Content-based (primary)
`recommend(positive=[profile_text], negative=[recent dislikes/bounces], filter=prefs + jurisdiction + device + language + availability)`

Re-rank blend:
```
score = w_sim * cosine_similarity + w_pop * popularity + w_new * fresh_bonus
where:
  w_new = discovery_bias / 100
  w_pop = popularity_weight / 100
  w_sim = 1 - (w_new + w_pop)
```

### B) Same-type users (collaborative, cold-ish but simple now)
- Find **nearest neighbors** of user in `users` collection (`profile_text`)
- Aggregate their top-played games (exclude current user history)
- Merge with A) via reciprocal rank fusion (RRF)

_Alternative later_: offline implicit MF or co-play embeddings (`collab`) and blend at query.

### C) Similar to a game (detail page)
`recommend(positive=[vec(game_id)], negative=[recently shown], filter=…)`

### Diversification
- Max-marginal-relevance (MMR) on top-K or simple genre/mechanic interleaving
- Exposure log to avoid repeating unclicked titles

---

## 5) API design (Go, Gin)

### Env
```
QDRANT_URL=http://qdrant:6333
QDRANT_COLLECTION_GAMES=games
QDRANT_COLLECTION_USERS=users
QDRANT_VECTOR_NAME=text
PORT=8080
```

### Endpoints
- `POST /prefs/:userID` → save preferences
- `POST /event` → ingest event and update profile state
- `POST /recommend/home`  
  Body: `{ "user_id":"u", "limit": 24 }`  
  Returns home rows:
  ```json
  {
    "rows": [
      {"title":"Because you played", "reason":"similar_to_profile", "items":[...]},
      {"title":"Players like you also played", "reason":"same_type_users", "items":[...]},
      {"title":"New & Hot", "reason":"fresh_plus_pop", "items":[...]}
    ]
  }
  ```
- `POST /recommend/similar`  
  Body: `{ "user_id":"u", "game_id":"g", "limit":12 }`
- `GET /games/:id` → payload detail (for UI)
- `GET /debug/profile/:userID` → current weights & vec stats (guard with admin flag)
- `POST /admin/reindex` → backfill vectors (dev only)

### Event body
```json
{
  "user_id": "u_42",
  "game_id": "g_book_of_sun",
  "event_type": "spin",        // open, spin, session_end, like, dislike, fav_add, fav_remove, bounce_5s
  "value": 20,                 // e.g., spins
  "ts": 1723555000
}
```

---

## 6) Flutter app requirements

### Platforms
- Android, iOS, Web (desktop optional)

### UX
- Home shows **three rows**:
  1) Because you played
  2) Players like you also played
  3) New & Hot
- Card shows: image, title, provider, feature tags, volatility chip
- Actions: **Play**, **Like**, **Not for me**, **Favorite**
- Settings drawer:
  - Discovery slider (0–100)
  - Popularity slider (0–100)
  - Filters: Provider, Mechanic, Theme, Language
  - Export/Clear history
- RG banner:
  - session timer, “Take a break”, cool-off indicator

### Project structure
```
lib/
  main.dart
  app_router.dart
  features/lobby/
    pages/home_page.dart
    pages/game_detail_page.dart
    widgets/game_card.dart
    widgets/row_section.dart
  features/settings/
    pages/settings_page.dart
  data/
    models/game.dart
    models/row_response.dart
    models/prefs.dart
    services/api_client.dart
    repositories/lobby_repository.dart
  state/
    providers.dart
    notifiers.dart
  utils/
    env.dart
    rg.dart
```

### pubspec.yaml (key deps)
```yaml
environment:
  sdk: ">=3.4.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
  flutter_riverpod: ^2.5.1
  dio: ^5.4.0
  go_router: ^14.2.0
  shared_preferences: ^2.2.3
  intl: ^0.19.0

dev_dependencies:
  flutter_test:
    sdk: flutter
  flutter_lints: ^4.0.0
```

### Models (example)
```dart
// lib/data/models/game.dart
class Game {
  final String id;
  final String title;
  final String provider;
  final List<String> mechanics;
  final List<String> featureTags;
  final List<String> themeTags;
  final int? year;
  final double? popularity;
  final String? imageUrl;

  Game({
    required this.id,
    required this.title,
    required this.provider,
    required this.mechanics,
    required this.featureTags,
    required this.themeTags,
    this.year,
    this.popularity,
    this.imageUrl,
  });

  factory Game.fromJson(Map<String, dynamic> j) => Game(
    id: j["game_id"],
    title: j["title"],
    provider: j["provider"] ?? "",
    mechanics: List<String>.from(j["mechanics"] ?? const []),
    featureTags: List<String>.from(j["feature_tags"] ?? const []),
    themeTags: List<String>.from(j["theme_tags"] ?? const []),
    year: j["year"],
    popularity: (j["popularity"] as num?)?.toDouble(),
    imageUrl: j["image_url"],
  );
}
```

```dart
// lib/data/models/row_response.dart
class LobbyRow {
  final String title;
  final String reason;
  final List<Game> items;

  LobbyRow({required this.title, required this.reason, required this.items});

  factory LobbyRow.fromJson(Map<String, dynamic> j) => LobbyRow(
    title: j["title"],
    reason: j["reason"],
    items: (j["items"] as List).map((e) => Game.fromJson(e)).toList(),
  );
}

class HomeRows {
  final List<LobbyRow> rows;
  HomeRows(this.rows);

  factory HomeRows.fromJson(Map<String, dynamic> j) =>
    HomeRows((j["rows"] as List).map((e) => LobbyRow.fromJson(e)).toList());
}
```

### API client
```dart
// lib/data/services/api_client.dart
import 'package:dio/dio.dart';

class ApiClient {
  final Dio _dio;

  ApiClient(String baseUrl, {String? token})
      : _dio = Dio(BaseOptions(baseUrl: baseUrl)) {
    if (token != null) {
      _dio.options.headers["Authorization"] = "Bearer $token";
    }
  }

  Future<Map<String, dynamic>> getGame(String id) async {
    final res = await _dio.get("/games/$id");
    return res.data as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> home(String userId, {int limit = 24}) async {
    final res = await _dio.post("/recommend/home", data: {
      "user_id": userId,
      "limit": limit,
    });
    return res.data as Map<String, dynamic>;
  }

  Future<void> sendEvent({
    required String userId,
    required String gameId,
    required String eventType,
    double? value,
  }) async {
    await _dio.post("/event", data: {
      "user_id": userId,
      "game_id": gameId,
      "event_type": eventType,
      if (value != null) "value": value,
    });
  }

  Future<void> setPrefs(String userId, Map<String, dynamic> prefs) async {
    await _dio.post("/prefs/$userId", data: prefs);
  }
}
```

### Riverpod providers
```dart
// lib/state/providers.dart
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/services/api_client.dart';
import '../utils/env.dart';

final apiProvider = Provider<ApiClient>((ref) {
  final baseUrl = Env.apiBaseUrl;
  return ApiClient(baseUrl);
});

final userIdProvider = StateProvider<String>((_) => "u_demo");

final homeRowsProvider = FutureProvider((ref) async {
  final api = ref.watch(apiProvider);
  final uid = ref.watch(userIdProvider);
  final data = await api.home(uid);
  return data;
});
```

### Home page skeleton
```dart
// lib/features/lobby/pages/home_page.dart
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../../state/providers.dart';
import '../widgets/row_section.dart';

class HomePage extends ConsumerWidget {
  const HomePage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final asyncRows = ref.watch(homeRowsProvider);
    return Scaffold(
      appBar: AppBar(title: const Text("Casino Lobby")),
      body: asyncRows.when(
        data: (data) {
          final rows = (data["rows"] as List).cast<Map<String, dynamic>>();
          return ListView.separated(
            padding: const EdgeInsets.all(12),
            itemBuilder: (_, i) => RowSection(rowJson: rows[i]),
            separatorBuilder: (_, __) => const SizedBox(height: 16),
            itemCount: rows.length,
          );
        },
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (e, st) => Center(child: Text("Error: $e")),
      ),
    );
  }
}
```

### Row & Card widgets
```dart
// lib/features/lobby/widgets/row_section.dart
import 'package:flutter/material.dart';
import 'game_card.dart';

class RowSection extends StatelessWidget {
  final Map<String, dynamic> rowJson;
  const RowSection({super.key, required this.rowJson});

  @override
  Widget build(BuildContext context) {
    final title = rowJson["title"] as String;
    final reason = rowJson["reason"] as String? ?? "";
    final items = (rowJson["items"] as List).cast<Map<String, dynamic>>();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Text(title, style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(width: 8),
            Chip(label: Text(reason)),
          ],
        ),
        const SizedBox(height: 8),
        SizedBox(
          height: 220,
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemBuilder: (_, i) => GameCard(gameJson: items[i]),
            separatorBuilder: (_, __) => const SizedBox(width: 12),
            itemCount: items.length,
          ),
        ),
      ],
    );
  }
}
```

```dart
// lib/features/lobby/widgets/game_card.dart
import 'package:flutter/material.dart';

class GameCard extends StatelessWidget {
  final Map<String, dynamic> gameJson;
  const GameCard({super.key, required this.gameJson});

  @override
  Widget build(BuildContext context) {
    final title = gameJson["title"] as String? ?? "Game";
    final provider = gameJson["provider"] as String? ?? "";
    final imageUrl = gameJson["image_url"] as String?;
    final genres = (gameJson["genres"] as List?)?.cast<String>() ?? const [];
    return SizedBox(
      width: 160,
      child: Card(
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: () {
            // TODO: navigate to detail, fire `open` event
          },
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              AspectRatio(
                aspectRatio: 16/9,
                child: imageUrl != null
                  ? Image.network(imageUrl, fit: BoxFit.cover)
                  : Container(color: Colors.grey.shade300),
              ),
              Padding(
                padding: const EdgeInsets.all(8.0),
                child: Text(title, maxLines: 2, overflow: TextOverflow.ellipsis),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 8.0),
                child: Text(provider, style: Theme.of(context).textTheme.bodySmall),
              ),
              const Spacer(),
              Padding(
                padding: const EdgeInsets.all(8.0),
                child: Wrap(
                  spacing: 4,
                  runSpacing: -8,
                  children: genres.take(3).map((g) => Chip(label: Text(g), visualDensity: VisualDensity.compact)).toList(),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
```

### Settings page (outline)
```dart
// lib/features/settings/pages/settings_page.dart
import 'package:flutter/material.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key});

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  double discovery = 30;
  double popularity = 25;
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text("Settings")),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          const Text("Recommendation Style"),
          const SizedBox(height: 8),
          Text("Discovery ${discovery.toInt()}%"),
          Slider(value: discovery, min: 0, max: 100, onChanged: (v) => setState(()=> discovery=v)),
          Text("Popularity ${popularity.toInt()}%"),
          Slider(value: popularity, min: 0, max: 100, onChanged: (v) => setState(()=> popularity=v)),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: () {
              // call /prefs/:userId with new values
            },
            child: const Text("Save"),
          )
        ],
      ),
    );
  }
}
```

### RG utilities (client-side)
```dart
// lib/utils/rg.dart
class RgSession {
  final DateTime start;
  final Duration limit;
  RgSession(this.start, this.limit);

  bool get due => DateTime.now().difference(start) > limit;
  Duration get remaining => limit - DateTime.now().difference(start);
}
```

---

## 7) ETL / Indexer (seed script)

- A small **Python** script `etl/index_games.py`:
  - Reads `seed_games.json`
  - Builds `text` embeddings via `sentence-transformers/all-MiniLM-L6-v2` (384-D, normalized)
  - Upserts to Qdrant `games` with payload fields above
- Provide `seed_games.json` (30–100 mock items) with varied mechanics/themes/providers

---

## 8) Testing & acceptance

- Unit:
  - profile update math (decay, weights) — server
  - row layout & card rendering — widget tests
  - filter builder — server
- Integration:
  - /event then /recommend returns items; excludes recently played
  - “same-type users” row present when neighbors exist; falls back gracefully
- Load:
  - 50 RPS recommend on 10k games returns < 120ms p95 (tune `ef_search`)
- Privacy/RG:
  - `x-rg-self-excluded: true` → only generic rows (no personalization)
  - Clear history endpoint wipes events and resets profile

Acceptance criteria:
- Backend + Flutter app run with `docker-compose up` (backend) and `flutter run` (app)
- Home shows 3 rows; feedback buttons emit events; recommendations change over time
- README documents env vars & runbook

---

## 9) Non-functional & deployment

- Dockerfiles for Go backend; optional for Flutter web build
- Health checks: `/healthz` (returns qdrant/db connectivity)
- Configurable HNSW:
  - `QDRANT_EF_SEARCH=128` (increase for quality)
  - `QDRANT_M=16`, `EF_CONSTRUCT=256` during indexing
- Nightly snapshot/export (Qdrant snapshots + DB backups)

---

## 10) Example curl (backend)

```bash
# Set prefs
curl -X POST localhost:8080/prefs/u_42 -H 'content-type: application/json' -d '{
  "languages":["en","tr"],
  "providers":["Amatic","PragmaticPlay"],
  "mechanics":["slots"],
  "jurisdictions":["NJ","PA"],
  "devices":["mobile","desktop"],
  "discovery_bias":30,
  "popularity_weight":25
}'

# Fire events
curl -X POST localhost:8080/event -H 'content-type: application/json' -d '{
  "user_id":"u_42", "game_id":"g_book_of_sun", "event_type":"like"
}'
curl -X POST localhost:8080/event -H 'content-type: application/json' -d '{
  "user_id":"u_42", "game_id":"g_wolf_gold", "event_type":"session_end", "value":1
}'

# Home recs
curl -X POST localhost:8080/recommend/home -H 'content-type: application/json' -d '{
  "user_id":"u_42", "limit":20
}'
```

---

## 11) Tasks for the agent (explicit)

1. Scaffold Go service with endpoints described; include env config & Dockerfile.  
2. Implement profile store (in-memory + Redis interface stub), decay math, and event ingestion.  
3. Implement Qdrant clients for `recommend` and `search` with payload filters.  
4. Build `/recommend/home` returning 3 rows with diversification.  
5. Build the **Flutter app**:
   - Riverpod providers, Dio client, simple router
   - Home page with three rows; GameCard component; Settings drawer
   - Event wiring (open, spin, like, dislike, fav_add)
   - RG banner with session timer; honor self-exclusion flags
6. Provide Python ETL to index `seed_games.json` into Qdrant.  
7. Add README with run instructions and example curl calls.  
8. Include basic tests (server + Flutter widget tests).  
9. Wire RG flags to disable personalization when active.

---

## 12) Nice-to-have (later)
- Multi-armed bandit to pick row order per user
- Per-mechanic specialized models (roulette vs. slots)
- Online learning of weights (Bayesian personalization)
- Reranker (XGBoost) trained on click/spin labels

---
