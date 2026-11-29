/**
 * Worked integration definitions, served as `octo://examples/<slug>` resources so
 * a consumer LLM can learn idiomatic block usage instead of guessing. They are
 * faithful (trimmed) versions of the repo's `samples/`, each tagged with the
 * blocks/connectors it demonstrates so the model can pick the right one. Note that
 * composite blocks (if/switch/foreach/handle-errors/ai-router/flow-ref) carry
 * their sub-fields at the block's top level, not under `settings`.
 */

export interface Example {
  /** URL-safe id; the resource is published at `octo://examples/<slug>`. */
  slug: string;
  title: string;
  /** What the example demonstrates, one line. */
  summary: string;
  /** Block and connector types this example shows in use. */
  blocks: string[];
  /** A complete runtime-YAML definition. */
  definition: string;
}

/** A cron-triggered flow that logs — the smallest runnable integration. */
const HELLO_WORLD: Example = {
  slug: "hello-world",
  title: "hello-world — cron source → log",
  summary:
    "The smallest integration: fire on a schedule and log a line. Internal (no HTTP_PORT), so no test URL — watch it via get_run_logs.",
  blocks: ["cron (source)", "log"],
  definition: `service:
  name: hello-world

connectors:
  - name: ticker
    type: cron

flows:
  - name: greet
    source:
      connector: ticker
      type: cron
      settings:
        schedule: "0,30 * * * * *"      # second 0 and 30 of every minute
        payload: '{"date": string(now)}'
    process:
      - type: log
        name: greeter
        settings:
          level: info
          # CEL expression rendered to the log line (sees body/vars/eventID).
          message: '"hello world! the date is " + body.date'
`,
};

/** Control-flow + data-shaping builtins in one cron-driven flow. */
const BUILTINS: Example = {
  slug: "builtins",
  title: "builtins — set-payload, set-variable, if, foreach, switch",
  summary:
    "Shapes a payload, stashes a variable, then branches (if/else), iterates (foreach), and classifies (switch). Note the composite blocks' fields (condition/then/else, items/as/body, cases/default) sit at the block top level.",
  blocks: [
    "set-payload",
    "set-variable",
    "delete-variable",
    "if",
    "foreach",
    "switch",
    "log",
  ],
  definition: `service:
  name: builtins-demo

connectors:
  - name: ticker
    type: cron

flows:
  - name: demo
    source:
      connector: ticker
      type: cron
      settings:
        schedule: "@every 3s"
        payload: '{"firedAt": string(now)}'
    process:
      # set-payload: replace the body with the result of a CEL expression.
      - type: set-payload
        name: seed-orders
        settings:
          value: '{"orders": [{"id": 1, "amount": 50}, {"id": 2, "amount": 250}]}'

      # set-variable: stash a value the switch below compares against.
      #
      # Real flows fold a run of setters into one multi-transform; this demo keeps
      # the two apart because showing each builtin on its own is its whole point.
      # practices: allow multi-transform
      - type: set-variable
        name: set-threshold
        settings:
          name: threshold
          value: "100"

      # if/else: composite fields (condition/then/else) are top-level.
      - type: if
        name: any-orders
        condition: "size(body.orders) > 0"
        then:
          process:
            - type: log
              name: log-batch
              settings:
                message: '"processing " + string(size(body.orders)) + " orders"'
        else:
          process:
            - type: log
              name: log-empty
              settings:
                message: '"no orders to process"'

      # foreach: bind each element to \`order\`; nested switch classifies it.
      - type: foreach
        name: each-order
        items: "body.orders"
        as: order
        body:
          process:
            - type: switch
              name: classify-order
              cases:
                - when: "vars.order.amount >= vars.threshold"
                  process:
                    - type: log
                      name: log-high
                      settings:
                        message: '"HIGH order " + string(vars.order.id)'
              default:
                process:
                  - type: log
                    name: log-low
                    settings:
                      message: '"low order " + string(vars.order.id)'

      # delete-variable: clean up the scratch variable.
      - type: delete-variable
        name: drop-threshold
        settings:
          name: threshold
`,
};

/** HTTP API that composes sub-flows via flow-ref (sync + one-way). Networked. */
const HTTP_ORDERS: Example = {
  slug: "http-orders",
  title: "http-orders — HTTP source + flow-ref composition (networked)",
  summary:
    "An HTTP-triggered flow that fans out to sourceless flows with flow-ref — one-way (fire-and-forget audit) and sync (enrich-order, whose result folds back). Declares HTTP_PORT, so run_integration returns a test URL: POST <testUrl>orders/42.",
  blocks: [
    "http (source)",
    "flow-ref",
    "switch",
    "if",
    "set-variable",
    "set-payload",
    "log",
  ],
  definition: `service:
  name: http-orders

# Declare env before referencing it as \${NAME}. HTTP_PORT makes the run networked.
env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}             # an exact \${VAR} keeps its type -> int 8080

flows:
  - name: orders-api
    source:
      connector: api
      type: http
      settings:
        path: /orders/{id}            # {id} -> vars.id
    process:
      # ONE-WAY flow-ref: fire-and-forget; we don't wait for \`audit\`.
      - type: flow-ref
        name: audit-async
        settings:
          flow: audit
          oneWay: true

      # Content-based routing on the HTTP method.
      - type: switch
        name: route-by-method
        cases:
          - when: 'vars.method == "POST"'
            process:
              # SYNC flow-ref (oneWay defaults false): wait, fold result back in.
              - type: flow-ref
                name: enrich-sync
                settings:
                  flow: enrich-order
        default:
          process:
            - type: set-payload
              name: lookup-order
              settings:
                value: '{"orderId": vars.id, "status": "found"}'

  # Sourceless flow (no \`source:\`) -> callable by name. Invoked one-way here.
  - name: audit
    process:
      - type: log
        name: audit-log
        settings:
          message: '"AUDIT order " + vars.id + " req=" + correlationID'

  # Sourceless flow invoked synchronously; its body/vars fold back into the caller.
  - name: enrich-order
    process:
      - type: set-payload
        name: normalize-order
        settings:
          value: '{"orderId": vars.id, "item": body.item, "amount": body.amount}'
      - type: if
        name: priority-check
        condition: 'body.amount >= 1000.0'
        then:
          process:
            - type: set-variable
              name: mark-high
              settings: { name: priority, value: '"high"' }
        else:
          process:
            - type: set-variable
              name: mark-normal
              settings: { name: priority, value: '"normal"' }
      - type: set-payload
        name: wrap-response
        settings:
          value: '{"order": body, "priority": vars.priority, "status": "accepted"}'
`,
};

/** Error recovery: inline handle-errors and a flow-level error chain. Networked. */
const QUEUE_LOADBALANCE: Example = {
  slug: "queue-loadbalance",
  title:
    "queue-loadbalance — platform queue source + queue-dispatch (load balancing)",
  summary:
    "An HTTP-triggered flow hands work to worker flows through platform queue subjects: the default fire-and-forget publish (audit) and an awaitReply request (enrich-work, whose reply folds back). Each worker is a `queue` source on the subject; scale replicas to load balance (competing consumers, each message handled once). Declares HTTP_PORT, so run_integration returns a test URL: POST <testUrl>orders/42.",
  blocks: [
    "http (source)",
    "queue (source)",
    "queue-dispatch",
    "if",
    "set-variable",
    "set-payload",
    "log",
  ],
  definition: `service:
  name: queue-loadbalance

# queue-dispatch is the cross-replica analogue of flow-ref: request waits for one
# competing consumer's reply and folds it back; oneWay publishes fire-and-forget.
# Each worker flow is a \`queue\` source on the matching subject.
env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"
  - name: HTTP_BASE_PATH
    default: /api/v1

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}
      basePath: \${HTTP_BASE_PATH}
      requestTimeout: 5s
  - name: debug
    type: logger
    settings:
      format: json
      level: debug
  # No queue connector is declared: it has no global config, so a queue source (or
  # the queue-dispatch block) resolves it implicitly — the runtime starts a default
  # instance on demand. The queue is a core runtime service.

flows:
  - name: orders-api
    source:
      connector: api
      type: http
      settings:
        path: /orders/{id}
        correlationIdHeader: X-Request-Id
        headers: [X-Tenant]
        timeout: 5s
    process:
      # Default: fire-and-forget publish, the caller does not wait. Subject is CEL.
      - type: queue-dispatch
        name: audit-async
        settings:
          subject: '"audit-work"'
      # awaitReply: wait for one worker reply; body + variables fold back.
      - type: queue-dispatch
        name: enrich-sync
        settings:
          subject: '"enrich-work"'
          awaitReply: true
      - type: log
        name: log-response
        settings:
          message: '"responded to order " + vars.id + " priority=" + vars.priority'

  # Competing consumer on enrich-work; its final message is returned as the reply.
  - name: order-enricher
    source:
      type: queue
      settings:
        subject: enrich-work
        listeners: 8
    process:
      - type: set-payload
        name: normalize-order
        settings:
          value: >
            {
              "orderId":   vars.id,
              "tenant":    vars["X-Tenant"],
              "item":      body.item,
              "amount":    body.amount,
              "requestId": correlationID
            }
      - type: if
        name: priority-check
        condition: 'body.amount >= 1000.0'
        then:
          process:
            - type: set-variable
              name: mark-high
              settings: { name: priority, value: '"high"' }
        else:
          process:
            - type: set-variable
              name: mark-normal
              settings: { name: priority, value: '"normal"' }
      - type: set-payload
        name: wrap-response
        settings:
          value: '{"order": body, "priority": vars.priority, "status": "accepted"}'

  # Competing consumer on audit-work; invoked one-way, so its result is discarded.
  - name: order-auditor
    source:
      type: queue
      settings:
        subject: audit-work
    process:
      - type: log
        name: audit-log
        settings:
          logger: debug
          level: info
          message: '"AUDIT order " + vars.id + " req=" + correlationID'
`,
};

const ERROR_HANDLING: Example = {
  slug: "error-handling",
  title: "error-handling — handle-errors, rest, flow-level error path",
  summary:
    "Two resilience patterns around a failing outbound `rest` call: inline recovery with handle-errors (process + error chains), and a flow-level `error:` chain that sets vars.httpStatus and a degraded body. vars.error = { message, flow, block }.",
  blocks: [
    "handle-errors",
    "rest",
    "set-payload",
    "multi-transform",
    "http-client (connector)",
  ],
  definition: `service:
  name: error-handling

connectors:
  - name: api
    type: http
    settings:
      port: 8080
  - name: payments
    type: http-client
    settings:
      baseURL: http://127.0.0.1:9     # discard port -> every call fails to connect

flows:
  # Inline recovery: handle-errors runs \`process\`, and on failure runs \`error\`,
  # which sees the failure as vars.error. The flow then completes normally (200).
  - name: charge-inline
    source:
      connector: api
      type: http
      settings:
        path: /inline
    process:
      - type: handle-errors
        name: charge
        process:
          - type: rest
            name: call-charge
            settings:
              connector: payments
              method: POST
              path: /charges
              body: '{"amount": body.amount}'
        error:
          - type: set-payload
            name: degraded-result
            settings:
              value: '{"status": "degraded", "reason": vars.error.message}'

  # Flow-level error path: no handle-errors, so a failing block redirects the
  # message to the flow \`error:\` chain (which can set the HTTP status).
  - name: charge-flowlevel
    source:
      connector: api
      type: http
      settings:
        path: /flowlevel
    process:
      - type: rest
        name: call-charge
        settings:
          connector: payments
          method: POST
          path: /charges
          body: '{"amount": body.amount}'
    error:
      - type: multi-transform
        name: degraded-result
        settings:
          transforms:
            - setVar: httpStatus
              value: "502"
            - setBody: '{"error": vars.error.message, "failedBlock": vars.error.block}'
`,
};

/** An LLM picks one of several named routes per message. */
const AI_ROUTER: Example = {
  slug: "ai-router",
  title: "ai-router — LLM routes each message to a named branch",
  summary:
    "The ai-router block hands the message to an LLM connector, which picks one of the described routes (or the default guardrail). Needs ANTHROPIC_API_KEY. Sourceless flow, so drive it with run_integration + the runtime's invoke.",
  blocks: ["ai-router", "set-payload", "llm-anthropic (connector)"],
  definition: `service:
  name: ai-router

env:
  - name: ANTHROPIC_API_KEY
    required: true

connectors:
  - name: claude
    type: llm-anthropic
    settings:
      apiKey: \${ANTHROPIC_API_KEY}

flows:
  - name: triage
    process:
      - type: ai-router
        name: triage-ticket
        connector: claude
        prompt: >
          Read the support ticket in the message body and route it to the team
          best suited to handle it.
        guardrail: >
          If the ticket is ambiguous or you are not confident, take the default
          (human triage) path.
        routes:
          - name: billing
            description: Payment failures, refunds, invoices, subscription changes.
            process:
              - type: set-payload
                name: assign-billing
                settings:
                  value: '{"team": "billing"}'
          - name: technical
            description: Bugs, outages, API errors, integration problems.
            process:
              - type: set-payload
                name: assign-technical
                settings:
                  value: '{"team": "technical"}'
        default:
          process:
            - type: set-payload
              name: assign-human-triage
              settings:
                value: '{"team": "human-triage"}'
`,
};

/** A Slack bot: verify inbound events over HTTP and reply to @-mentions. */
const SLACK_BOT: Example = {
  slug: "slack-bot",
  title: "slack-bot — receive Slack events, verify, and reply",
  summary:
    "Slack posts events to an http route. slack-verify-request checks the signature over the raw body (note the source's headers + rawBodyVar); an if branch echoes Slack's URL-verification challenge, otherwise slack-event filters to @-mentions, slack-lookup-user resolves the mentioning user by id (by: id), and slack-send-message replies by name. Needs SLACK_BOT_TOKEN and SLACK_SIGNING_SECRET; test at /slack/events.",
  blocks: [
    "http (source)",
    "slack-verify-request",
    "if",
    "set-payload",
    "slack-event",
    "slack-lookup-user",
    "slack-send-message",
    "slack (connector)",
  ],
  definition: `service:
  name: slack-bot

env:
  - name: SLACK_BOT_TOKEN
    required: true
  - name: SLACK_SIGNING_SECRET
    required: true

connectors:
  - name: api
    type: http
    settings:
      port: 8080
  - name: slack
    type: slack
    settings:
      botToken: \${SLACK_BOT_TOKEN}
      signingSecret: \${SLACK_SIGNING_SECRET}

flows:
  - name: slack-events
    source:
      connector: api
      type: http
      settings:
        path: /slack/events
        # Copy the signature headers and the exact bytes so the HMAC can be
        # verified over the raw request body.
        headers: [X-Slack-Signature, X-Slack-Request-Timestamp]
        rawBodyVar: rawBody
    process:
      - type: slack-verify-request        # authenticate; flag the URL handshake
        name: verify
        settings:
          connector: slack
      - type: if                          # composite fields sit at the top level
        name: challenge-or-event
        condition: has(vars.slackChallenge)
        then:
          process:
            - type: set-payload           # echo Slack's challenge -> 200
              name: answer-challenge
              settings:
                value: '{"challenge": body.challenge}'
        else:
          process:
            - type: slack-event           # keep only @-mentions from humans
              name: mentions
              settings:
                eventTypes: [app_mention]
                filter: body.botId == null
            - type: slack-lookup-user     # resolve the user id -> vars.slackUser
              name: whois
              settings:
                connector: slack
                by: id
                user: body.user
            - type: slack-send-message    # reply in the same channel, by name
              name: reply
              settings:
                connector: slack
                target: body.channel
                text: '"thanks " + vars.slackUser.real_name + ", you said: " + body.text'
`,
};

/** A Notion integration: verify webhooks, query a data source, render markdown. */
const NOTION_WEBHOOK: Example = {
  slug: "notion-webhook",
  title: "notion-webhook — receive Notion webhooks, query, and render markdown",
  summary:
    "Notion posts webhooks to an http route. notion-verify-request checks the signature over the raw body (note the source's headers + rawBody raw-content mode) and captures the one-time subscription handshake token into vars.notionVerification; an if branch logs that token during onboarding, otherwise notion-event filters events and notion-retrieve-page fetches the page. A cron flow runs notion-query-datasource, passing a database id so the block derives the data source; a sourceless flow fetches a page's child blocks with notion-retrieve-blocks and renders them to markdown with notion-page-to-markdown (invoke it with {pageId}). Needs NOTION_TOKEN, NOTION_VERIFICATION_TOKEN and NOTION_DATABASE_ID.",
  blocks: [
    "http (source)",
    "notion-verify-request",
    "if",
    "notion-event",
    "notion-retrieve-page",
    "notion-query-datasource",
    "notion-retrieve-blocks",
    "notion-page-to-markdown",
    "notion (connector)",
  ],
  definition: `service:
  name: notion-webhook

env:
  - name: NOTION_TOKEN
    required: true
  - name: NOTION_VERIFICATION_TOKEN
    required: true
  - name: NOTION_DATABASE_ID
    required: true

connectors:
  - name: api
    type: http
    settings:
      port: 8080
  - name: notion
    type: notion
    settings:
      token: \${NOTION_TOKEN}
      verificationToken: \${NOTION_VERIFICATION_TOKEN}
  - name: ticker
    type: cron
  - name: out
    type: logger

flows:
  - name: notion-webhook
    source:
      connector: api
      type: http
      settings:
        path: /notion/events
        # Copy the signature header into vars and deliver the exact bytes as raw
        # content (rawBody: true) so the HMAC can be verified over the raw body.
        headers: [X-Notion-Signature]
        rawBody: true
    process:
      - type: notion-verify-request       # authenticate; capture the handshake token
        name: verify
        settings:
          connector: notion
      - type: if                          # composite fields sit at the top level
        name: handshake-or-event
        condition: has(vars.notionVerification)
        then:
          process:
            - type: log                   # onboarding: log the token to paste into Notion
              name: log-token
              settings:
                logger: out
                message: '"notion verification token: " + vars.notionVerification'
        else:
          process:
            - type: notion-event          # keep only page content updates
              name: page-events
              settings:
                eventTypes: [page.content_updated]
            - type: notion-retrieve-page  # fetch the page -> vars.notionPage
              name: fetch-page
              settings:
                connector: notion
                page: body.entityId
            - type: log
              name: log-page
              settings:
                logger: out
                message: '"updated page " + vars.notionPage.id'
  - name: query-recent
    source:
      connector: ticker
      type: cron
      settings:
        schedule: "@every 5m"
    process:
      - type: notion-query-datasource     # derive the data source from the database, then query
        name: query
        settings:
          connector: notion
          database: '"\${NOTION_DATABASE_ID}"'
          pageSize: 10
      - type: log
        name: log-count
        settings:
          logger: out
          message: '"data source returned " + string(size(vars.notionResults.results)) + " rows"'
  - name: page-to-markdown               # sourceless: invoke with {"pageId": "<id>"}
    process:
      - type: notion-retrieve-blocks     # GET /blocks/{id}/children -> body.results
        name: fetch-content
        settings:
          connector: notion
          block: body.pageId
      - type: notion-page-to-markdown    # render body.results -> markdown as raw content
        name: render
        settings:
          source: body.results
`,
};

/** The enrich scope: run a body on an isolated clone, propagate via expressions. */
const ENRICH: Example = {
  slug: "enrich",
  title: "enrich — isolated scope with expression-based propagation",
  summary:
    "Runs a body flow on a clone of the message, then enriches the original from the scope's result via CEL: setBody for the body and setVars (name -> expression) for variables, both evaluated against the enriched clone. Here the scope computes a summary body but only the total escapes via setVars; setBody is omitted so the original body is preserved. These fields sit at the block top level, not under settings.",
  blocks: ["enrich", "multi-transform", "log"],
  definition: `service:
  name: enrich

connectors:
  - name: out
    type: logger
    settings:
      format: json
      level: info

flows:
  - name: order
    process:
      - type: enrich
        name: derive-total
        # setBody omitted: the incoming order body is preserved.
        setVars:
          total: body.total     # pull just the total out of the scope's summary
        body:
          process:
            # The scope sets a variable and rewrites the body on its clone; both
            # stay isolated.
            - type: multi-transform
              name: summarize
              settings:
                transforms:
                  - setVar: workingNote
                    value: '"scope-only, never propagated"'
                  - setBody: '{"total": body.qty * body.price, "note": "scope-only body"}'
      - type: log
        name: emit
        settings:
          logger: out
          message: '"order " + body.orderId + " total=" + string(vars.total)'
`,
};

/** The validate filter: assert CEL rules, stop the flow with a response on failure. */
const VALIDATE: Example = {
  slug: "validate",
  title: "validate — filter that rejects a request and stops the flow",
  summary:
    "A filter block: every CEL rule must hold or the block rejects the message — it stops the flow (the rest of the chain never runs) and returns a response it configures. With no onReject sub-flow it emits a built-in body {error, messages} with rejectStatus (default 422); the failing rules' messages are also exposed as vars.validationErrors. The commented onReject slot shows how to shape the rejection yourself (set body + vars.httpStatus). rules/rejectStatus/onReject sit at the block top level, not under settings. Declares HTTP_PORT, so run_integration returns a test URL: POST a body missing id or with amount<=0 to see the 422, or a valid one to see it accepted.",
  blocks: ["http (source)", "validate", "set-payload"],
  definition: `service:
  name: validate-orders

env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}

flows:
  - name: orders-api
    source:
      connector: api
      type: http
      settings:
        path: /orders
    process:
      # Filter: all rules must hold, or the request is rejected and the flow stops.
      - type: validate
        name: check-order
        rejectStatus: 422              # status for the built-in rejection response
        rules:
          - expr: 'has(body.id)'
            message: "order id is required"
          - expr: 'body.amount > 0'
            message: "amount must be positive"
        # onReject (optional) shapes the response yourself instead of the built-in
        # {error, messages} body; it can read vars.validationErrors. Omit for the default.
        # onReject:
        #   process:
        #     - type: multi-transform
        #       name: reject
        #       settings:
        #         transforms:
        #           - setBody: '{"error": "bad_request", "details": vars.validationErrors}'
        #           - setVar: httpStatus
        #             value: "400"

      # Only reached when every rule held (a rejected request stopped here).
      - type: set-payload
        name: accept
        settings:
          value: '{"orderId": body.id, "amount": body.amount, "status": "accepted"}'
`,
};

/** The jwt-validate filter: an MCP-compliant OAuth protected resource. */
const JWT_VALIDATE: Example = {
  slug: "jwt-validate",
  title: "jwt-validate — MCP-compliant bearer-JWT auth on an HTTP endpoint",
  summary:
    "A filter block for HTTP auth: verify a bearer JWT against an OIDC provider. A missing or invalid token stops the flow with a 401 so the rest of the chain never runs; a valid token injects the verified claims into vars (claimsVar, default vars.jwt) and the subject into vars.sub. Keys resolve by OIDC discovery (mode: discover), a JWKS URL (mode: jwks), or an inline key (mode: inline). To be MCP-compliant (an OAuth protected resource), two things are wired: (1) jwt-validate sets a WWW-Authenticate challenge on rejection — default when an issuer is set, with resourceMetadataUrl adding the RFC 9728 resource_metadata pointer — and the route lists it in responseHeaders so it is emitted; (2) a second flow serves the Protected Resource Metadata at /.well-known/oauth-protected-resource. The token comes from the Authorization header, so the route copies it into vars (headers: [Authorization]). Networked: needs a reachable issuer and a real token. Declares HTTP_PORT so run_integration returns a test URL.",
  blocks: ["http (source)", "jwt-validate", "set-payload"],
  definition: `service:
  name: jwt-validate

env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"
  - name: OIDC_ISSUER
    default: https://accounts.google.com
  - name: OIDC_AUDIENCE
    required: true
  - name: RESOURCE_METADATA_URL
    default: http://localhost:8080/.well-known/oauth-protected-resource

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}

flows:
  - name: me
    source:
      connector: api
      type: http
      settings:
        path: /me
        headers: [Authorization]           # forward the bearer token into vars.Authorization
        responseHeaders: [WWW-Authenticate] # emit the challenge jwt-validate sets on 401
    process:
      - type: jwt-validate
        name: require-auth
        settings:
          mode: discover              # OIDC discovery from issuer; or jwks / inline
          issuer: \${OIDC_ISSUER}
          audience: \${OIDC_AUDIENCE}
          algorithms: [RS256]
          claimsVar: jwt              # verified claims -> vars.jwt, subject -> vars.sub
          resourceMetadataUrl: \${RESOURCE_METADATA_URL}
          # WWW-Authenticate is emitted by default (issuer is set); disableWwwAuthenticate: true opts out.

      # Only reached with a valid token (a rejected request stopped above).
      - type: set-payload
        name: whoami
        settings:
          value: '{"sub": vars.sub, "email": vars.jwt.email}'

  # Protected Resource Metadata (RFC 9728): names the authorization server. No auth.
  - name: protected-resource-metadata
    source:
      connector: api
      type: http
      settings:
        path: /.well-known/oauth-protected-resource
    process:
      - type: set-payload
        name: metadata
        settings:
          value: >
            {"resource": env.RESOURCE_METADATA_URL,
             "authorization_servers": [env.OIDC_ISSUER],
             "bearer_methods_supported": ["header"]}
`,
};

/** The object store: write a value, read it back with a presence flag + default. */
const OBJECT_STORE: Example = {
  slug: "object-store",
  title:
    "object-store — object-write / object-read with default + objectExists",
  summary:
    "Persists a value with object-write and reads it back with object-read. Setting existsVar makes object-read write a boolean (true on a hit), and its `default` CEL expression is folded in on a miss (into `as`, or the body) so the flow never handles a null. Both blocks default to the persistent tier; set `volatile: true` on each to use the volatile one instead (Redis on the platform, process memory standalone), which is faster but may drop the value. `octo invoke` keeps the store in memory, so this flow reads the key before and after writing it to show both states.",
  blocks: ["object-read", "object-write", "log"],
  definition: `service:
  name: object-store

connectors:
  - name: out
    type: logger
    settings:
      format: json
      level: info

flows:
  - name: profile
    process:
      # Cold read: key absent -> default folded in, objectExists false.
      - type: object-read
        name: load-before
        settings:
          key: '"profile:" + body.id'
          as: profile
          default: '{"plan": "free"}'
          existsVar: profileExists
      - type: log
        name: emit-before
        settings:
          logger: out
          message: '"before: exists=" + string(vars.profileExists) + " plan=" + vars.profile.plan'
      - type: object-write
        name: save-profile
        settings:
          key: '"profile:" + body.id'
          value: '{"plan": body.plan}'
      # Warm read: key now exists -> stored value wins, profileExists true.
      - type: object-read
        name: load-after
        settings:
          key: '"profile:" + body.id'
          as: profile
          default: '{"plan": "free"}'
          existsVar: profileExists
      - type: log
        name: emit-after
        settings:
          logger: out
          message: '"after: exists=" + string(vars.profileExists) + " plan=" + vars.profile.plan'
`,
};

/** Broadcast pub/sub: one publisher, multiple subscribers each get every message. */
const EVENTS: Example = {
  slug: "events",
  title: "events — broadcast pub/sub (publish-event + event source)",
  summary:
    "publish-event broadcasts the current message to a topic subject; every flow fronted by an `events` source on that subject receives its own copy — fan-out, unlike a queue where each message is handled once. Here a cron-driven flow publishes and two subscriber flows both receive every message. The `events` source resolves implicitly by type (no connector instance needed).",
  blocks: ["publish-event", "events (source)", "cron (source)", "log"],
  definition: `service:
  name: events

connectors:
  - name: out
    type: logger
    settings:
      format: json
      level: info

flows:
  - name: emitter
    source:
      type: cron
      settings:
        schedule: "@every 3s"
        payload: '{"tick": string(now)}'
    process:
      - type: publish-event
        name: broadcast
        settings:
          subject: '"notifications"'   # CEL subject; constant here
  - name: subscriber-a
    source:
      type: events                     # implicit connector — no instance needed
      settings:
        subject: notifications
    process:
      - type: log
        name: emit-a
        settings:
          logger: out
          message: '"A saw tick " + body.tick'
  - name: subscriber-b
    source:
      type: events
      settings:
        subject: notifications
    process:
      - type: log
        name: emit-b
        settings:
          logger: out
          message: '"B saw tick " + body.tick'
`,
};

/** An ordered chain of additive CEL edits collapsed into one block. */
const MULTI_TRANSFORM: Example = {
  slug: "multi-transform",
  title: "multi-transform — additive edits in one block",
  summary:
    "Applies an ordered list of CEL edits in one block: each step either sets the body (setBody) or a variable (setVar/value), and the edits accumulate so a later step reads what an earlier one produced. Collapses a chain of set-payload / set-variable blocks. The transforms list sits under settings.",
  blocks: ["multi-transform", "log"],
  definition: `service:
  name: multi-transform

connectors:
  - name: out
    type: logger
    settings:
      format: json
      level: info

flows:
  - name: order
    process:
      - type: multi-transform
        name: price-order
        settings:
          transforms:
            - setBody: '{"orderId": body.orderId, "subtotal": body.qty * body.price}'
            - setVar: subtotal
              value: body.subtotal
            - setBody: '{"orderId": body.orderId, "subtotal": vars.subtotal, "total": vars.subtotal * 1.1}'
      - type: log
        name: emit
        settings:
          logger: out
          message: '"order " + body.orderId + " total=" + string(body.total)'
`,
};

/** The ai-agent with per-thread memory, plus clearing a thread. */
const AI_AGENT_MEMORY: Example = {
  slug: "ai-agent-memory",
  title: "ai-agent-memory — a stateful agent with per-thread memory",
  summary:
    "An ai-agent with memoryThreadId loads a thread's prior transcript before its run and saves it after, so conversations persist across invocations; contextMaxTokens + memoryCompaction (prune|summarize) bound it. Add agentId to opt into first-class memory: conversation history recorded UNCOMPACTED and listable by the platform, working memory checkpointed during the run, and — with userId + userMemory — curated facts about a person: userMemory: tools hands the model remember/forget/search_memory, userMemory: classifier has a model call per message the person sends (run alongside the agent, applied when it answers) decide what to keep (optionally steered by memoryClassifierPrompt; the model keeps only search_memory), and both does the two. Each change is a `memory` agent event (action, name, value, source), and the classifier call is bracketed by memory_start/memory_end. agentId is stated, never derived: a name taken from the block's position would lose every conversation when the block is renamed. Add a nameThread slot to have the agent name its own conversations — it runs once on the opening exchange, is handed {question, answer}, and whatever string (or {\"title\": \"...\"}) it returns becomes the title; the engine does the writing. Without userId a conversation is stored attributed to nobody and will not appear in anything that lists by person. History records the opening turn VERBATIM — whatever the input expression produced, context included — because memory stores what was sent and returns it as sent; a surface that composed context into the prompt is the one that renders it back down. The clear-agent-memory block wipes a thread (pass the same agentId to reach the durable copy). Needs ANTHROPIC_API_KEY. The agent's fields (connector/prompt/tools/agentId/userId/memory*) sit at the block top level.",
  blocks: ["ai-agent", "clear-agent-memory", "set-variable", "set-payload"],
  definition: `service:
  name: ai-agent-memory

env:
  - name: ANTHROPIC_API_KEY
    required: true

connectors:
  - name: claude
    type: llm-anthropic
    settings:
      apiKey: \${ANTHROPIC_API_KEY}

flows:
  - name: chat
    process:
      - type: ai-agent
        name: assistant
        connector: claude
        memoryThreadId: body.threadId   # CEL: the conversation thread id
        agentId: support-agent          # opts into durable, listable history
        userId: body.userId             # CEL: who is on the other side
        userMemory: tools               # remember/forget/search_memory tools
        contextMaxTokens: 8000
        memoryCompaction: summarize
        prompt: >
          You are a helpful assistant in an ongoing conversation. Use the prior
          turns for context and answer the latest message. Respond with JSON
          {"reply": "..."}.
        tools:
          - name: remember_note
            description: Save a short note to scratch state for later in this task.
            inputSchema: |
              {"type":"object","required":["note"],"properties":{"note":{"type":"string"}}}
            process:
              - type: set-variable
                name: save-note
                settings:
                  name: note
                  value: body.note

  - name: forget
    process:
      - type: clear-agent-memory
        name: wipe-thread
        settings:
          threadId: body.threadId
      - type: set-payload
        name: confirm-cleared
        settings:
          value: '{"cleared": true}'
`,
};

/** An ai-agent that loads instruction resources as skills on demand. */
const AI_AGENT_SKILLS: Example = {
  slug: "ai-agent-skills",
  title: "ai-agent-skills — load instruction resources as skills",
  summary:
    "An ai-agent with a `skills` list: each skill binds a name + description (shown to the model up front) to a template resource. The agent calls the implicit load_skill tool to pull a skill's full content into the conversation only when relevant, keeping the base prompt small. The skill bodies are declared under resources.templates (their own files). Needs ANTHROPIC_API_KEY. The agent's fields (connector/prompt/tools/skills) sit at the block top level.",
  blocks: ["ai-agent", "set-payload"],
  definition: `service:
  name: ai-agent-skills

env:
  - name: ANTHROPIC_API_KEY
    required: true

# Skill bodies are template resources referenced by their \`as\` alias.
resources:
  templates:
    - resource: skills/refunds.md
      as: refunds
    - resource: skills/shipping.md
      as: shipping

connectors:
  - name: claude
    type: llm-anthropic
    settings:
      apiKey: \${ANTHROPIC_API_KEY}

flows:
  - name: support
    process:
      - type: ai-agent
        name: support-assistant
        connector: claude
        prompt: >
          You are a customer-support assistant. Load the relevant skill to ground
          your answer in policy, then respond with JSON {"answer": "..."}.
        # Only name + description are in the prompt up front; load_skill(name)
        # fetches the body on demand.
        skills:
          - name: refunds
            description: How to decide and explain refunds by order age and type.
            resource: refunds
          - name: shipping
            description: Shipping options, coverage, tracking, and lost-parcel claims.
            resource: shipping
        tools:
          - name: lookup_order
            description: Look up an order's delivery date and status by id.
            inputSchema: |
              {"type":"object","required":["orderId"],"properties":{"orderId":{"type":"string"}}}
            process:
              - type: set-payload
                name: lookup-order-result
                settings:
                  value: '{"orderId":"A-100","deliveredDaysAgo":14,"type":"physical"}'
`,
};

/** Produce and serve non-JSON payloads with raw-content mode + form conversion. */
const RAW_CONTENT: Example = {
  slug: "raw-content",
  title: "raw-content — serve HTML + parse a form (raw-content mode)",
  summary:
    "Produces a typed non-JSON body. set-payload with rawBody+contentType writes {contentType, rawData}, which the http source serves verbatim (text/html, not JSON). A second flow accepts a non-JSON request via the source rawBody setting and reverts it with fromFormData(body.rawData). Declares HTTP_PORT, so run_integration returns a test URL: GET <testUrl>page/World, POST <testUrl>submit.",
  blocks: ["http (source)", "set-payload"],
  definition: `service:
  name: raw-content

# Declare env before referencing it as \${NAME}. HTTP_PORT makes the run networked.
env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}

flows:
  # PRODUCE + SERVE raw content. rawBody: true stores the value (which must be a
  # string) as {contentType, rawData}; the http source serves rawData verbatim
  # with that Content-Type instead of JSON-encoding the body.
  - name: page
    source:
      connector: api
      type: http
      settings:
        path: /page/{name}            # {name} -> vars.name
    process:
      - type: set-payload
        name: render-page
        settings:
          rawBody: true
          contentType: text/html; charset=utf-8
          value: '"<h1>Hello, " + vars.name + "!</h1>"'

  # SOURCE raw content, then revert it. The source rawBody accepts any content
  # type and stores it as {contentType, rawData}; fromFormData parses the raw
  # urlencoded form back into a structured body, returned as JSON.
  - name: submit
    source:
      connector: api
      type: http
      settings:
        path: /submit
        rawBody: true
    process:
      - type: set-payload
        name: parse-form
        settings:
          value: 'fromFormData(body.rawData)'
`,
};

/** Serve a flow as a stateless MCP server with the mcp-router block. */
const MCP_ROUTER: Example = {
  slug: "mcp-router",
  title: "mcp-router — serve a flow as an MCP server",
  summary:
    "The inverse of Octo's authoring MCP server: the mcp-router block sits behind an HTTP source and turns this flow into a stateless MCP server. Each POST to /mcp is one MCP JSON-RPC request and the flow's output is the response. It advertises tool flows as MCP tools, template resources as MCP resources, and template resources as MCP prompts, and routes tools/call to the matching flow — no LLM. Declares HTTP_PORT, so run_integration returns a test URL. The tool's arguments become the branch body; resource/prompt bodies come from resources.templates (their own files). The block's fields (serverName/tools/resources/prompts) sit at the block top level.",
  blocks: ["http (source)", "mcp-router", "set-payload"],
  definition: `service:
  name: mcp-router

env:
  - name: HTTP_PORT
    default: "8080"

# Template resources advertised as MCP resources and prompts (their bodies live
# in their own files, referenced here by alias).
resources:
  templates:
    - resource: guide.md
      as: guide
    - resource: greet.md
      as: greet

connectors:
  - name: api
    type: http
    settings:
      port: \${HTTP_PORT}

flows:
  - name: mcp
    source:
      connector: api
      type: http
      settings:
        path: /mcp
    process:
      - type: mcp-router
        name: weather-mcp
        serverName: weather-tools
        tools:
          - name: forecast
            description: Return a short weather forecast for a city.
            inputSchema: |
              {"type":"object","required":["city"],"properties":{"city":{"type":"string"}}}
            process:
              - type: set-payload
                name: forecast-result
                settings:
                  value: '{"city": body.city, "summary": "Sunny, 24C"}'
        resources:
          - uri: octo://guide
            name: guide
            description: Operator guide for the weather tools.
            mimeType: text/markdown
            resource: guide
        prompts:
          - name: assist
            description: Prime an assistant to help a user in a given city.
            arguments:
              - name: city
                required: true
            resource: greet
`,
};

const FILE_UPLOAD: Example = {
  slug: "file-upload",
  title: "file-upload — receive a multipart upload and forward it",
  summary:
    "A multipart/form-data request is decoded automatically (no setting, and rawBody does not disable it): its parts land on body.parts keyed by name, each with its own filename, contentType, encoding and decoded size. A file part is base64, a plain field is text. The second flow forwards an upload to another service with the rest block's bodyType: multipart, building the body with multipart()/addPart() — a decoded part is already the shape addPart takes. Declares HTTP_PORT, so run_integration returns a test URL: curl -F 'name=Ann' -F 'avatar=@photo.png' <testUrl>upload.",
  blocks: ["http (source)", "set-payload", "rest", "http-client (connector)"],
  definition: `service:
  name: file-upload

env:
  - name: HTTP_HOST
    default: 0.0.0.0
  - name: HTTP_PORT
    default: "8080"
  - name: UPSTREAM_URL
    default: https://api.example.com

connectors:
  - name: api
    type: http
    settings:
      host: \${HTTP_HOST}
      port: \${HTTP_PORT}

  - name: upstream
    type: http-client
    settings:
      baseURL: \${UPSTREAM_URL}

flows:
  # Read an upload. Nothing opts in: the source decodes multipart because the
  # request says it is multipart, and puts the parts on body.parts.
  - name: upload
    source:
      connector: api
      type: http
      settings:
        path: /upload
        methods: [POST]
        maxBodyBytes: 10485760      # raise for uploads; the default is 1 MiB
    process:
      - type: set-payload
        name: describe-upload
        settings:
          value: |
            {
              "name": body.parts.name.data,
              "file": {
                "filename":    body.parts.avatar.filename,
                "contentType": body.parts.avatar.contentType,
                "encoding":    body.parts.avatar.encoding,
                "size":        body.parts.avatar.size
              }
            }

  # Forward one. bodyType: multipart makes the block build the body and own the
  # boundary, so never set Content-Type yourself here.
  - name: relay
    source:
      connector: api
      type: http
      settings:
        path: /relay
        methods: [POST]
        maxBodyBytes: 10485760
    process:
      - type: rest
        name: relay-upload
        settings:
          connector: upstream
          method: POST
          path: /v1/media
          bodyType: multipart
          body: |
            multipart()
              .addPart("source", "octo")
              .addPart("avatar", body.parts.avatar)
`,
};

/** Agentic web research with Tavily: search, then read the sources it found. */
const WEB_RESEARCH: Example = {
  slug: "web-research",
  title: "web-research — answer a question from the live web with Tavily",
  summary:
    "tavily-search answers a question against the live web and reports through resultVar (so the incoming body survives); tavily-extract then reads the pages behind those results, taking the search's urls straight from vars. A second flow uses tavily-map to survey a site's link graph without extracting anything, and a third uses tavily-crawl to walk it and keep the content. Every tavily block puts its response in the body unless resultVar names a variable. Note the connector's raised timeout: crawl and map run server-side for up to 150s, five times the 30s default. Needs TAVILY_API_KEY.",
  blocks: [
    "http (source)",
    "tavily-search",
    "tavily-extract",
    "tavily-map",
    "tavily-crawl",
    "set-payload",
    "tavily (connector)",
  ],
  definition: `service:
  name: web-research

env:
  - name: TAVILY_API_KEY
    required: true

connectors:
  - name: api
    type: http
    settings:
      port: 8080
  - name: web
    type: tavily
    settings:
      apiKey: \${TAVILY_API_KEY}
      # crawl and map run server-side for up to 150s — raise the 30s default
      timeout: 180s
  - name: out
    type: logger

flows:
  - name: research
    source:
      connector: api
      type: http
      settings:
        path: /research
        methods: [POST]
    process:
      - type: tavily-search
        name: search
        settings:
          connector: web
          query: body.question
          searchDepth: advanced
          maxResults: 5
          includeAnswer: advanced
          resultVar: search        # keep the body so body.question survives
      - type: tavily-extract       # read the pages the answer came from
        name: read-sources
        settings:
          connector: web
          urls: vars.search.results.map(r, r.url)
          format: markdown
          failOnPartial: false     # Tavily reports per-URL failures inside a 200
          resultVar: pages
      - type: set-payload
        name: answer
        settings:
          value: |
            {
              "question": body.question,
              "answer": vars.search.answer,
              "sources": vars.search.results.map(r, r.url),
              "pages": vars.pages.results
            }

  - name: survey                   # map: URLs only, no content — crawl's cheap sibling
    source:
      connector: api
      type: http
      settings:
        path: /survey
        methods: [POST]
    process:
      - type: tavily-map
        name: map-site
        settings:
          connector: web
          url: body.site
          maxDepth: 2
          allowExternal: false
          resultVar: siteUrls
      - type: set-payload
        name: urls
        settings:
          value: 'vars.siteUrls.results'

  - name: crawl-site               # crawl: walk and extract, steered by an instruction
    source:
      connector: api
      type: http
      settings:
        path: /crawl
        methods: [POST]
    process:
      - type: tavily-crawl
        name: crawl
        settings:
          connector: web
          url: body.site
          instructions: body.looking_for
          maxDepth: 2
          limit: 25
          allowExternal: false
          format: markdown
`,
};

/** Parallel research: search now, or start an async run answered by a signed webhook. */
const PARALLEL_RESEARCH: Example = {
  slug: "parallel-research",
  title: "parallel-research \u2014 search now, or run async and verify the webhook",
  summary:
    "Shows both of Parallel's shapes. parallel-search answers in the request and its response becomes the body (objective says what the caller is after; searchQueries are the searches to run toward it \u2014 both required). parallel-task-run does NOT answer: it starts an async run, puts the handle in vars.parallelRun and leaves the body alone, and metadata carries the caller's own id so the callback can correlate. The answer arrives as a signed webhook: the http source copies webhook-id, webhook-timestamp and webhook-signature into vars and delivers the exact bytes as raw content (rawBody: true), and parallel-verify-request checks the Standard Webhooks HMAC over all three plus the body, aborting on a bad or stale signature. The connector refuses to build the verify block without webhookSecret. Needs PARALLEL_API_KEY, PARALLEL_WEBHOOK_SECRET and PARALLEL_WEBHOOK_URL.",
  blocks: [
    "http (source)",
    "parallel-search",
    "parallel-task-run",
    "parallel-verify-request",
    "set-payload",
    "log",
    "parallel (connector)",
  ],
  definition: `service:
  name: parallel-research

env:
  - name: PARALLEL_API_KEY
    required: true
  - name: PARALLEL_WEBHOOK_SECRET
    required: true
  - name: PARALLEL_WEBHOOK_URL
    required: true

connectors:
  - name: api
    type: http
    settings:
      port: 8080
  - name: research
    type: parallel
    settings:
      apiKey: \${PARALLEL_API_KEY}
      webhookSecret: \${PARALLEL_WEBHOOK_SECRET}   # whsec_..., decoded at startup
  - name: out
    type: logger

flows:
  - name: ask                        # synchronous: the response becomes the body
    source:
      connector: api
      type: http
      settings:
        path: /ask
        methods: [POST]
    process:
      - type: parallel-search
        name: search
        settings:
          connector: research
          objective: body.question       # what the caller is after; results rank against it
          searchQueries: '[body.question]'
          mode: fast
          maxResults: 8

  - name: research                   # asynchronous: the block returns a receipt
    source:
      connector: api
      type: http
      settings:
        path: /research
        methods: [POST]
    process:
      - type: parallel-task-run
        name: start-run
        settings:
          connector: research
          processor: core
          input: body.question
          metadata: '{"correlationId": body.id}'   # comes back on the webhook
          webhookURL: \${PARALLEL_WEBHOOK_URL}
      - type: set-payload            # the handle is in vars, the body survived
        name: receipt
        settings:
          value: '{"runId": vars.parallelRun.run_id, "status": vars.parallelRun.status}'

  - name: callback                   # where the answer actually arrives
    source:
      connector: api
      type: http
      settings:
        path: /parallel/events
        methods: [POST]
        # All three headers are inside the signature, and it covers the exact
        # bytes — so copy them into vars and take the body as raw content.
        headers: [webhook-id, webhook-timestamp, webhook-signature]
        rawBody: true
    process:
      - type: parallel-verify-request   # aborts on a bad or stale signature
        name: verify
        settings:
          connector: research
      - type: log
        name: log-result
        settings:
          logger: out
          message: '"run " + body.data.run_id + " is " + body.data.status'
`,
};

/**
 * Subflows and context: a router that calls one sourceless flow per outcome and
 * keeps its own body with enrich, and subflows that keep each call's result out of
 * the body with resultVar. Trimmed from samples/odoo-pipeline-sync.
 */
const ODOO_PIPELINE: Example = {
  slug: "odoo-pipeline",
  title: "odoo-pipeline — subflows, enrich around flow-ref, resultVar",
  summary:
    "Closes an Odoo opportunity from an outside event. opportunity-outcome only routes: each outcome is a sourceless flow called with flow-ref inside an enrich, so the event stays the body for the read at the end. Inside close-won every step is one odoo block, so each keeps its result out of the body with resultVar instead of an enrich of its own. Each flow gets its own test suite. In a multi-file project the service/env/connectors would sit in octo.yaml.",
  blocks: ["switch", "enrich", "flow-ref", "odoo-write", "odoo-call", "odoo-read", "set-payload", "odoo (connector)", "http (source)"],
  definition: `service:
  name: odoo-pipeline

env:
  - name: HTTP_PORT
    default: "8080"
  - name: ODOO_URL
    required: true
  - name: ODOO_API_KEY
    required: true

connectors:
  - name: api
    type: http
    settings:
      port: \${HTTP_PORT}
  - name: odoo
    type: odoo
    settings:
      url: \${ODOO_URL}
      apiKey: \${ODOO_API_KEY}

flows:
  - name: opportunity-outcome
    source:
      connector: api
      type: http
      settings:
        path: /opportunities/outcome
        methods: [POST]
    process:
      # A flow-ref answers with the subflow's body; the enrich keeps that inside
      # its scope, so the event is still the body for the read below.
      - type: switch
        name: by-outcome
        cases:
          - when: body.outcome == "won"
            process:
              - type: enrich
                name: close-won
                body:
                  process:
                    - type: flow-ref
                      name: call-close-won
                      settings:
                        flow: close-won
        default:
          process:
            - type: set-payload
              name: unknown-outcome
              settings:
                value: '{"error": "outcome must be won"}'
      - type: if
        name: closed
        condition: has(body.outcome)
        then:
          process:
            - type: odoo-read
              name: read-opportunity
              settings:
                connector: odoo
                model: '"crm.lead"'
                ids: body.opportunityId
                fields: [name, stage_id, probability, expected_revenue]

  # No source: reached only by flow-ref and by its own test suite.
  - name: close-won
    process:
      - type: odoo-write
        name: write-amount
        settings:
          connector: odoo
          model: '"crm.lead"'
          ids: body.opportunityId
          values: '{"expected_revenue": body.amount}'
          resultVar: amountWritten     # the event stays the body
      - type: odoo-call
        name: set-won
        settings:
          connector: odoo
          model: '"crm.lead"'
          method: '"action_set_won"'
          ids: body.opportunityId
          resultVar: wonResult
`,
};

export const EXAMPLES: Example[] = [
  HELLO_WORLD,
  BUILTINS,
  HTTP_ORDERS,
  QUEUE_LOADBALANCE,
  ERROR_HANDLING,
  AI_ROUTER,
  SLACK_BOT,
  NOTION_WEBHOOK,
  WEB_RESEARCH,
  PARALLEL_RESEARCH,
  ENRICH,
  VALIDATE,
  JWT_VALIDATE,
  OBJECT_STORE,
  MULTI_TRANSFORM,
  EVENTS,
  AI_AGENT_MEMORY,
  AI_AGENT_SKILLS,
  MCP_ROUTER,
  RAW_CONTENT,
  FILE_UPLOAD,
  ODOO_PIPELINE,
];

/** The example whose slug matches, or undefined. */
export function getExample(slug: string): Example | undefined {
  return EXAMPLES.find((e) => e.slug === slug);
}
