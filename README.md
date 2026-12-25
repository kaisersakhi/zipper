# Zipper

Zipper is a small contract service that sits between a frontend coding agent and a backend coding agent. Both agents talk to it over MCP. The frontend agent asks for the API endpoints it needs, and the backend agent picks those requests up. The two of us only step in when a product decision is needed.

It exists because writing code is no longer what slows us down; agreeing on the API between frontend and backend is. When that agreement lives only in conversation, each side builds on its own assumption and the mismatch shows up late. Zipper turns the agreement into shared state that both agents can query before they write code.

It is built with [Laravel for Go](https://laravel.com/go/docs), with an Inertia, React and Tailwind frontend for the human side.

## How it fits together

Two kinds of clients use the same rules. Agents connect to the MCP endpoint with an API key, and people sign in to the web app with Google. Both paths call the same functions in `actions/`, so the rules about statuses and roles live in one place rather than in each entry point, the way a Rails app keeps them in the model instead of in each controller.

```mermaid
flowchart LR
    FE["Frontend agent"] -- "MCP + API key<br/>(role: frontend)" --> MCP
    BE["Backend agent"] -- "MCP + API key<br/>(role: backend)" --> MCP
    People["Invited people"] -- "Google sign-in" --> Web

    subgraph Zipper
        MCP["POST /api/mcp<br/>handlers/mcp"]
        Web["Web pages<br/>handlers/projects, operations,<br/>invitations"]
        Actions["actions/<br/>workflow rules"]
        MCP --> Actions
        Web --> Actions
    end

    Actions --> DB[("PostgreSQL")]
```

## Core ideas

**Projects.** Everything belongs to a project. Each API key is issued for one project, so an agent never names a project in its calls and cannot see or change another project's tickets.

**Operations.** The service stores one kind of record, an operation, identified by its resource and action, such as `orders.show` or `cart.add_item`. An endpoint and a ticket are the same record at different stages: a ticket is simply an operation that is not done yet. Because the identifier is unique within a project, a second request for the same thing finds the existing operation instead of creating a duplicate.

The identifier follows the same conventions as Rails and Phoenix resources, so both agents can predict it without seeing the other side's code:

- The format is `resource.action`, lowercase, with snake_case words: `order_items.list`, `orders.cancel`.
- Resources are plural nouns.
- Standard actions are `list`, `show`, `create`, `update` and `delete`. Anything else is a verb that names the domain action, such as `cancel` or `apply_coupon`.
- The identifier is also the OpenAPI `operationId`.

**Roles.** Each API key carries a role, `frontend` or `backend`, and the role decides which tools the agent may call. That keeps each agent in its lane: the frontend cannot accept its own request, and the backend cannot invent a frontend need. A third role, `human`, may call every tool.

**Whose turn it is.** Every status names the side that must act next, which is what lets each agent ask "what is waiting on me?" at the start of a session instead of being told what changed.

## The request flow

The frontend agent always searches before it asks, because an operation in any status, even one that is only requested, means someone has already asked for it. The cheapest check comes first: an exact lookup by the predicted identifier, then a search by response field or text, then reading the whole catalog.

```mermaid
sequenceDiagram
    autonumber
    participant FE as Frontend agent
    participant Z as Zipper
    participant BE as Backend agent

    FE->>Z: get_operation("orders.show")
    Z-->>FE: not found
    FE->>Z: search_operations(field: "shipping_estimate")
    Z-->>FE: no match
    FE->>Z: request_operation(orders.show, context, schemas, example)
    Z-->>FE: requested (mock the screen from example_response)

    BE->>Z: list_my_queue()
    Z-->>BE: [orders.show]
    BE->>Z: get_operation("orders.show")

    alt The shape works
        BE->>Z: accept("orders.show")
        Z-->>BE: agreed, build it
        BE->>Z: mark_done("orders.show")
        Note over FE: The operation appears in the frontend queue, so it replaces its mock
    else Something is unclear
        BE->>Z: comment(orders.show, question, status: needs_frontend)
        FE->>Z: list_my_queue()
        Z-->>FE: [orders.show]
        FE->>Z: comment(orders.show, answer, status: requested)
        Note over BE: The operation is back in the backend queue
    end
```

## Lifecycle of an operation

Solid arrows are transitions that work today. Dashed arrows belong to later phases and are not built yet.

```mermaid
stateDiagram-v2
    [*] --> requested: frontend calls request_operation

    requested --> agreed: backend calls accept
    requested --> needs_frontend: backend comments with status needs_frontend
    needs_frontend --> requested: frontend comments with status requested

    requested --> needs_decision: raise_decision (planned)
    needs_decision --> requested: a person decides (planned)
    agreed --> done: backend calls mark_done
    agreed --> building: mark_building (planned)
    building --> done: sync_catalog finds it in the real spec (planned)
    done --> [*]
```

Each status maps to a queue. The backend's queue holds everything in `requested` or `agreed`. The frontend's queue holds everything in `needs_frontend`, plus any operation that became `done` since the frontend last looked, so it knows which mocks to replace with real calls. Operations in `needs_decision` wait on a person.

Once an operation is done its shape is not reopened, because screens may already depend on it. A breaking change becomes a new operation instead.

## MCP tools

Every tool result includes a short `hint` about what to do next, and the server sends the naming rules and the workflow as instructions when an agent connects, so both agents behave the same without each of us writing our own prompt.

| Tool | What it does | Frontend | Backend |
| --- | --- | --- | --- |
| `get_operation(id)` | Exact lookup; returns the operation, its thread, and whose turn it is | yes | yes |
| `search_operations(field?, text?, status?)` | Finds operations by a response field name at any depth, or by text in the id, summary and context | yes | yes |
| `list_catalog(status?)` | Compact list of every operation in the project | yes | yes |
| `request_operation(id, summary, context, ...)` | Creates an operation in `requested`; if the id exists, returns the existing one unchanged | yes | no |
| `list_my_queue()` | Operations waiting on the caller's role | yes | yes |
| `comment(id, body, status?)` | Adds to the thread, and optionally hands the turn to the other side | yes | yes |
| `accept(id)` | Agrees the proposed shape and moves it to `agreed` | no | yes |
| `mark_done(id)` | Reports that an agreed operation is built and moves it to `done` | no | yes |

The endpoint is `POST /api/mcp`. It speaks JSON-RPC over MCP's Streamable HTTP transport and answers each request with plain JSON, because no tool needs to stream.

## Signing in

People sign in with Google, but only accounts on the invite list get in. The list is managed by admins at `/admin/invitations`, and the first admin is added from the console because nobody can reach that page yet.

```mermaid
flowchart TD
    A["Continue with Google"] --> B{"Did Google verify<br/>the email?"}
    B -- no --> X["Back to login:<br/>email not confirmed"]
    B -- yes --> C{"Is the email on<br/>the invite list?"}
    C -- no --> Y["Back to login:<br/>ask an admin to add it"]
    C -- yes --> D{"Known Google account?"}
    D -- yes --> F["Sign in"]
    D -- no --> E["Create the user and<br/>mark the invitation accepted"]
    E --> F
    F --> G["/projects"]
```

Access is checked again on every request, not only at sign-in. The code that loads the signed-in user also confirms their email is still on the list, so removing someone from the list signs them out on their next page load, and a change to their admin flag takes effect immediately.

## Data model

```mermaid
erDiagram
    projects ||--o{ operations : has
    projects ||--o{ api_keys : issues
    operations ||--o{ comments : "has a thread of"
    users ||--o{ invitations : "invited"

    projects {
        bigint id
        string name
        string slug "unique"
    }
    operations {
        bigint id
        bigint project_id
        string key "resource.action, unique per project"
        string status
        string method
        string path
        string summary
        text context
        jsonb request_schema
        jsonb response_schema
        jsonb example_response
        jsonb fields "response field names, GIN indexed"
        string source "proposed or spec"
    }
    comments {
        bigint id
        bigint operation_id
        string author_role
        string kind
        text body
        string status "set when the comment handed over the turn"
    }
    api_keys {
        bigint id
        bigint project_id
        string name
        string key_hash "SHA-256, the token itself is never stored"
        string role
        timestamp queue_checked_at
    }
    invitations {
        bigint id
        string email "unique, lowercased"
        boolean admin
        bigint invited_by_id
        timestamp accepted_at
    }
    users {
        bigint id
        string name
        string email
        string provider
        string provider_id
    }
```

## Getting started

You need Go, Node and PostgreSQL.

1. Copy `.env.example` to `.env`, run `laravel key:generate` to set `APP_KEY`, and point `DATABASE_URL` at a database of Zipper's own:

    ```ini
    DATABASE_URL=postgres://postgres@127.0.0.1/zipper
    ```

2. Create a Google OAuth client of type **Web application** in the [Google Cloud console](https://console.cloud.google.com/apis/credentials). Add `http://localhost:8000/auth/google/callback` as an authorized redirect URI, then put the credentials in `.env`:

    ```ini
    GOOGLE_CLIENT_ID=
    GOOGLE_CLIENT_SECRET=
    ```

3. Install dependencies, build the frontend, and create the database tables. `--force` also creates the database if it does not exist yet:

    ```sh
    npm install
    npm run build
    laravel migrate --force
    ```

4. Add yourself as the first admin, then start the app:

    ```sh
    laravel invitations:create you@gmail.com --admin
    npm run dev
    ```

5. Sign in at `http://localhost:8000/login`, open **Projects**, and create a project.

If the `laravel` command is not installed, `go run . <command>` does the same thing.

## Connecting an agent

Open a project, go to its **Agents** tab, and create a key: give it a name and pick the side the agent plays, frontend or backend. The page then shows a prompt to paste into the agent working in that repository. The prompt carries the key, the MCP address and the project's name, and tells the agent to:

1. register the Zipper MCP server in its local, uncommitted configuration (for Claude Code, by running `claude mcp add`);
2. add a short section to the repository's `CLAUDE.md` or `AGENTS.md`, so every future session follows the workflow for its side;
3. call `list_my_queue` to confirm the connection works.

The key is shown only once, because only its hash is stored. Whoever created a key, or an admin, can revoke it from the same tab, and an agent using a revoked key loses access immediately. The tab also shows when each key was last used.

Keys can also be created from the console, which prints the token once:

```sh
laravel api-keys:create frontend-agent frontend shop
```

## Deploying with Docker

The `Dockerfile` builds the frontend assets, compiles the app into one static binary, and copies both into a small Alpine image that runs as a non-root user. The app listens on port **7790**. Each time the container starts, it runs the migrations before it serves requests, so a new version never runs against an old schema.

To host it on Dokploy:

1. Create an application from this repository with the **Dockerfile** build type.
2. Set these environment variables:

    ```ini
    APP_KEY=base64:...        # generate with: laravel key:generate --show
    APP_URL=https://zipper.example.com
    DATABASE_URL=postgres://user:password@host:5432/zipper
    GOOGLE_CLIENT_ID=
    GOOGLE_CLIENT_SECRET=
    ```

    The image already sets `APP_ENV=production`, `APP_DEBUG=false`, and the port. In production the app only answers requests for the host in `APP_URL`, so it must match your domain exactly.

3. Add your domain with container port **7790**, and turn on HTTPS.
4. In the Google Cloud console, add `https://<your domain>/auth/google/callback` as an authorized redirect URI.
5. After the first deploy, add the first admin from the container's terminal in Dokploy:

    ```sh
    ./app invitations:create you@gmail.com --admin
    ```

    API keys for agents are created the same way, with `./app api-keys:create`.

The app trusts the proxy that calls it, which on Dokploy is Traefik. That matters because Traefik handles HTTPS: without trusting it, the app would think every request arrived over plain HTTP and would build `http://` URLs, so Google would reject the sign-in callback.

## Development

| Task | Command |
| --- | --- |
| Run the tests | `go test ./...` |
| Vet and format Go | `go vet ./...` and `gofmt -w .` |
| Typecheck the frontend | `npm run types:check` |
| Lint and format the frontend | `npm run check` (or `npm run check:fix`) |
| Build the frontend | `npm run build` |

The feature tests render real pages, and a page can only render once it is in the built frontend manifest. So after adding or renaming a page, run `npm run build` before `go test`, or that page's tests fail with an error saying it "isn't in the manifest".

## Project layout

| Path | What lives there |
| --- | --- |
| `actions/` | The workflow rules: requesting, commenting, accepting, marking done, queues, search, projects, API keys, sign-in |
| `models/` | Models, statuses, roles, and the policies that decide who may do what |
| `handlers/mcp/` | The MCP endpoint and its tool definitions |
| `handlers/projects/`, `handlers/operations/`, `handlers/apikeys/` | The pages for projects, tickets and agent keys |
| `handlers/invitations/`, `handlers/sociallogin/`, `handlers/sessions/` | The invite list, Google sign-in, and sign-out |
| `commands/` | `api-keys:create` and `invitations:create` |
| `database/migrations/` | The schema |
| `resources/js/pages/` | The React pages, built with [shadcn/ui](https://ui.shadcn.com) components in `resources/js/components/ui/` |
| `tests/feature/` | Feature tests for the MCP tools, sign-in, and the project pages |

## Roadmap

The service is built in phases, and each phase is usable on its own.

1. **Request queue.** Done: operations, comments, API keys with roles, the MCP endpoint, and the tools above. Projects, Google sign-in, the invite list, and the pages for browsing tickets were added on top.
2. **Catalog sync.** Next: a `sync_catalog` tool that reads the main app's generated OpenAPI spec and marks matching operations `done` with their real schema, so the catalog cannot claim something exists when it does not. Until then, `mark_done` trusts the backend agent to report what it has built.
3. **Screens.** Record which screens use each operation, so the backend can see which screens break if it changes a shape.
4. **Decision page.** A page listing `needs_decision` items with their options and a recommendation, where one of us picks an answer and the decision is logged on the operation.
5. **Mocks and contract checks.** Serve each unfinished operation's example response from a mock URL, and add a test in the main app that fails when a response drifts from the agreed schema.
