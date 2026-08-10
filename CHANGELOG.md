# Changelog

## 2026/08/10 - vol-2/cap13b

This change implements graceful HTTP server shutdown for `SIGINT` and `SIGTERM`, allowing active requests to drain within a configurable timeout before forcing remaining connections closed.

It also preserves database availability throughout server shutdown, adds deterministic lifecycle coverage, documents operational requirements, and closes the completed server-lifecycle backlog.

1. **`cmd/main.go`**

   * Added a process lifecycle context using `signal.NotifyContext` for `SIGINT` and `SIGTERM`.
   * Refactored application startup to pass the lifecycle context through `run` and `runConfigured`.
   * Extended the HTTP server abstraction with graceful `Shutdown` and forced `Close` operations.
   * Ran `ListenAndServe` asynchronously so server completion and process cancellation can be coordinated.
   * Added configurable graceful shutdown deadlines and forced closure when shutdown fails or times out.
   * Preserved shutdown, close, and serving failures with contextual wrapping and `errors.Join`.
   * Normalized `nil` and `http.ErrServerClosed` as expected server termination results.
   * Added lifecycle logs for shutdown initiation, successful completion, and forced closure.
   * Kept database cleanup deferred until the HTTP server has fully stopped.

2. **`cmd/main_test.go`**

   * Added coverage for context-aware flag validation and application execution.
   * Verified that the PostgreSQL pool remains available during request drainage and closes only after the server stops.
   * Replaced the synchronous server stub with a channel-controlled test double for deterministic concurrency tests.
   * Covered spontaneous server completion, graceful shutdown, deadline expiration, forced closure, and lifecycle logging.
   * Verified shutdown deadlines and ensured forced closure is not invoked on successful graceful shutdown.
   * Added tests confirming that shutdown, close, and serving errors remain individually discoverable when combined.
   * Added unit coverage for serving and closing error normalization.

3. **`internal/bootstrap`**

   * Added `ShutdownTimeout` to the application configuration.
   * Loaded `SHUTDOWN_TIMEOUT_SECONDS` with a default value of 10 seconds.
   * Added validation requiring the shutdown timeout to be greater than zero.
   * Added tests for explicit and default timeout values, non-numeric input, zero, and negative durations.
   * Updated existing valid configuration fixtures to include the required shutdown timeout.

4. **Environment configuration examples**

   * Added `SHUTDOWN_TIMEOUT_SECONDS=10` to `.env.dev.example`, `.env.test.example`, `.env.stag.example`, and `.env.prod.example`.

5. **`README.md`**

   * Documented controlled shutdown behavior for `SIGINT`, `Ctrl+C`, and `SIGTERM`.
   * Described request drainage, PostgreSQL pool lifecycle, timeout configuration, validation, forced closure, and shutdown logging.
   * Recorded the 20-second production termination allowance required around the 10-second internal timeout.
   * Clarified that graceful shutdown does not independently provide zero-downtime deployment.
   * Documented the current limitations for SSE, WebSocket, and hijacked HTTP connections.

6. **`docs/backlogs/closed`**

   * Moved the server lifecycle backlog and task checklist into the closed backlog folder.
   * Corrected task-document references to use the `001` backlog identifier.
   * Marked all implementation, testing, documentation, and validation tasks as completed.
   * Updated the main backlog with its completion date, successful validation record, and deferred operational limitations.

7. **`CHANGELOG.md`**

   * Updated the existing planning entry to reference the backlog documents in their new closed locations.

### Conclusion

The API now responds to termination signals with a bounded graceful shutdown, retains shared database resources during HTTP drainage, and falls back to forced closure while preserving all relevant errors.

Configuration examples, operational documentation, deterministic tests, and closed backlog records now reflect the completed server lifecycle implementation.

## 2026/08/10 - vol-2/cap13a

This change adds the planning documentation for implementing a predictable HTTP server lifecycle and graceful shutdown flow. It defines the intended process-signal handling, configurable drainage timeout, forced-close fallback, and resource-release ordering.

The documentation also provides an implementation checklist covering configuration, concurrency coordination, error preservation, deterministic testing, operational guidance, and final validation.

1. **`docs/backlogs/closed/001-ciclo-de-vida-do-servidor.md`**

   * Added a P0 backlog for graceful HTTP server shutdown in response to `SIGINT` and `SIGTERM`.
   * Defined a configurable `SHUTDOWN_TIMEOUT_SECONDS` value with a 10-second default and validation that rejects zero or negative durations.
   * Specified the coordination between `ListenAndServe`, process-context cancellation, `Shutdown`, and the `Close` fallback.
   * Established that the shutdown drainage context must remain independent from the canceled process context.
   * Defined error normalization for expected server closure and preservation of shutdown, close, and serving failures.
   * Documented the required ordering that keeps the PostgreSQL pool available until the HTTP server and active requests have finished.
   * Added implementation stages, mandatory test scenarios, acceptance criteria, dependencies, operational impacts, and known risks.
   * Recorded decisions for the default timeout, the 20-second production termination limit, additional-signal handling, and shutdown lifecycle logging.
   * Clarified excluded concerns, including readiness checks, zero-downtime deployment, streaming connections, request timeouts, and migration strategy.

2. **`docs/backlogs/closed/001-ciclo-de-vida-do-servidor-tasks.md`**

   * Added an execution checklist derived from the graceful-shutdown backlog decisions.
   * Broke the work into ordered tasks for bootstrap configuration, process lifecycle context, server result normalization, graceful drainage, forced closure, composition-root integration, documentation, and final validation.
   * Defined deterministic concurrency tests using controllable channels without real signals, network ports, sleeps, or timing-dependent behavior.
   * Included test coverage for spontaneous server termination, cancellation, timeout expiration, forced closure, combined errors, lifecycle logs, and PostgreSQL resource ordering.
   * Added environment-example updates and operational documentation requirements for internal and external shutdown limits.
   * Established completion rules requiring implementation tasks and their nearby tests to be completed together.
   * Added final checks for formatting, targeted tests, race detection, dependency changes, migrations, HTTP contract stability, and backlog closure.

### Conclusion

The change set provides an implementation-ready specification and task plan for graceful server shutdown. It establishes the expected runtime behavior, failure semantics, resource lifecycle, testing strategy, and operational limits without changing application code or the HTTP contract.

## 2026/07/23 - upgrade/list-patch-delete

This change completes the shopping-list CRUD by adding authenticated, owner-only update and deletion operations across the application, transport, persistence, routing, and API documentation layers.

It also improves server error handling and testability, expands automated coverage, updates project documentation and backlog status, and removes obsolete repository workflow guidance and Makefile helpers.

1. **`internal/lists/application`**

   * Added partial list updates through `UpdateListInput`, including no-op handling when the name is omitted.
   * Added list deletion with owner authorization.
   * Centralized list-name trimming and validation for both creation and updates.
   * Extracted shared list lookup and not-found error translation.
   * Added comprehensive tests for authorization, validation, normalization, repository errors, missing lists, no-op updates, and deletion behavior.

2. **`internal/lists/domain/repository.go` and `internal/lists/infrastructure`**

   * Extended the list repository contract with update and delete operations.
   * Implemented PostgreSQL-backed list updates with refreshed timestamps and returned list state.
   * Implemented deletion with affected-row verification and not-found handling.
   * Added repository tests covering successful mutations, missing records, query and scan failures, execution errors, and affected-row errors.

3. **`internal/lists/transport`**

   * Added HTTP handlers for `PATCH /lists/{id}` and `DELETE /lists/{id}`.
   * Added partial-update request parsing that distinguishes omitted names from `null`, non-string values, and valid strings.
   * Added UUID validation, authenticated-user propagation, validation errors, data-envelope responses, and `204 No Content` deletion responses.
   * Expanded handler tests across successful requests, malformed bodies, invalid identifiers, missing authentication, validation failures, no-op updates, and forwarded service errors.

4. **`cmd/register_routes.go` and `cmd/list_routes_test.go`**

   * Registered protected PATCH and DELETE routes for individual lists.
   * Added route-level tests confirming both endpoints reject unauthenticated requests and invoke the correct service operation for authenticated users.

5. **`cmd/main.go` and `cmd/main_test.go`**

   * Refactored application startup into a testable `run` function that returns contextual initialization errors.
   * Added explicit database-close error logging.
   * Extracted HTTP serving behind an interface and treated `http.ErrServerClosed` as a normal shutdown condition.
   * Added tests for normal shutdown, error-free termination, and unexpected server failures.

6. **`internal/integration/sql_repositories_test.go`**

   * Updated user fixtures to satisfy the required password-hash constraint.
   * Changed the list cascade test to exercise the SQL list repository deletion method and verify the deleted list is no longer found.
   * Updated refresh-token test timing to use the current UTC time.

7. **`docs/swagger/openapi.yaml`**

   * Expanded the OpenAPI specification to cover list creation, listing, retrieval, partial update, and deletion.
   * Added bearer authentication, list identifiers, request schemas, list representations, collection responses, and documented error outcomes.
   * Updated the specification scope to identify item contracts as the remaining documentation gap.

8. **`README.md`, `docs/api.md`, `docs/api.en.md`, and `docs/projeto.md`**

   * Updated the documented feature set to mark list CRUD as complete.
   * Documented PATCH validation and no-op semantics, owner-only authorization, DELETE behavior, response statuses, and referential deletion of items and memberships.
   * Clarified that user and item operations remain partial and synchronized the stated OpenAPI coverage.

9. **`docs/pendencias.md`**

   * Added a prioritized technical and functional backlog covering security, HTTP robustness, health checks, item operations, sharing, OpenAPI synchronization, CORS, account management, observability, client authentication, attachments, and events.
   * Recorded list CRUD and legacy schema cleanup as completed while identifying the remaining operational and product work.

10. **Project workflow files**

   * Removed the obsolete `AGENTS.md` project guidance and its README reference.
   * Removed Git, commit, diff, push, pull, and pull-request workflow targets and variables from the `Makefile`.
   * Added `.commit/` to `.gitignore`.

### Conclusion

The change set delivers complete, authenticated shopping-list CRUD with owner-restricted mutation behavior and PostgreSQL persistence. Validation, error translation, route protection, and cascade behavior are covered across unit, route, repository, and integration tests.

The API and project documentation now reflect the implemented behavior, while startup handling and the new backlog provide a clearer foundation for the remaining operational and product work.

## 2026/07/23 - vol-02/cap12b

This update consolidates the GoList project documentation around its current implementation, formalizes its transition from a book-driven example to an independent product, removes obsolete placeholder handlers, corrects the user creation DTO name, and introduces database migrations to eliminate the legacy sessions table and require password hashes for all users.

### 1. Updated the project overview in `README.md`

* Reframed GoList as an independently evolving product with an HTTP API written in Go.
* Clarified that the project originated alongside *Go - Essencial Volume 2* but now has its own architecture, lifecycle, and roadmap.
* Documented the temporary development freeze for architectural review.
* Added a summary of the currently implemented features:

  * user registration;
  * JWT authentication;
  * persisted refresh tokens;
  * token renewal and logout;
  * protected Bearer routes;
  * list and item operations;
  * role-based authorization;
  * PostgreSQL persistence;
  * versioned migrations;
  * HTTP middleware;
  * unit and integration tests.
* Explicitly identified incomplete CRUD operations and future work involving sharing, attachments, SSE, observability, and production hardening.
* Updated the documentation references and clarified that PostgreSQL, `database/sql`, and versioned migrations are already part of the implementation.

### 2. Removed obsolete placeholder handlers

Removed the initial placeholder implementations that returned static text responses:

* `cmd/users.go`;
* `cmd/lists.go`;
* `cmd/items.go`.

These handlers had been superseded by the modular implementations under `internal/`.

### 3. Removed obsolete placeholder handler tests

Deleted `cmd/handlers_test.go`, which tested the removed static handlers and simulated response-writing failures.

The current handlers are covered within their corresponding modules and transport-layer test suites.

### 4. Corrected the user creation DTO name

Renamed the incorrectly declared:

```go
CreateUseDTO
```

to:

```go
CreateUserDTO
```

The corrected type name was propagated through:

* the user repository contract;
* the user application service;
* the SQL repository;
* route test repositories;
* authentication tests;
* transport tests;
* application tests;
* SQL repository tests;
* integration tests.

This change fixes the naming error without altering the DTO structure or repository behavior.

### 5. Reworked the Portuguese API documentation

Updated `docs/api.md` to describe only the routes currently registered and operational.

The document now includes:

* base URL and JSON envelope conventions;
* request ID behavior;
* standardized error codes;
* Bearer authentication requirements;
* a table of implemented endpoints;
* user registration behavior;
* login, refresh, and logout flows;
* list creation, listing, and retrieval;
* item creation and update operations;
* request and response examples;
* current role permissions for `viewer`, `editor`, and `owner`;
* known limitations of the current PATCH implementation;
* the current divergence between implemented routes and the OpenAPI specification.

### 6. Reworked the English API documentation

Updated `docs/api.en.md` to mirror the current Portuguese API documentation.

The English version now documents:

* API conventions;
* authentication requirements;
* implemented endpoints;
* principal request bodies;
* refresh-token behavior;
* list and item operations;
* role-based permissions;
* current OpenAPI coverage limitations.

### 7. Expanded the project documentation

Revised `docs/projeto.md` to reflect the current state and future direction of GoList.

The document now:

* defines GoList as an independent product;
* separates its lifecycle into base formation and independent evolution;
* explains the temporary architectural review period;
* clarifies the relationship between the project and the book;
* distinguishes the product vision from implemented HTTP behavior;
* documents implemented and pending functionality;
* updates domain descriptions to match the current authentication and persistence model;
* distinguishes intended routes from routes currently available;
* replaces future-tense architectural descriptions with the current modular monolith structure;
* documents the existing `auth`, `users`, `lists`, and `items` modules;
* describes the responsibilities of `bootstrap` and `shared`;
* updates persistence decisions to reflect the current PostgreSQL implementation;
* records UUIDs, migrations, repository tests, JWT authentication, and current authorization behavior as implemented decisions;
* preserves attachments, events, SSE, and observability as roadmap items.

### 8. Removed the previous pending-items document

Deleted `docs/pendencias.md`, which previously described:

* support for multiple CORS origins;
* client application authentication using app tokens;
* refresh-token rotation and reuse detection.

References to the project backlog remain in the revised documentation and should be reconciled with the intended replacement or restoration of the pending-items inventory.

### 9. Clarified the partial OpenAPI coverage

Updated `docs/swagger/openapi.yaml` to state explicitly that the specification currently covers:

* user registration;
* authentication flows.

The description also records that list and item routes are already implemented but still need to be added to the OpenAPI contract.

### 10. Added a migration to remove the legacy sessions table

Added migration `000007_drop_sessions`:

* the up migration removes the obsolete `sessions` table;
* the down migration recreates the table, its constraints, and indexes.

This aligns the database schema with the persisted refresh-token authentication model.

### 11. Required password hashes for all users

Added migration `000008_require_user_password_hash`:

* legacy users with a null `password_hash` receive the invalid bcrypt marker `!`;
* the `users.password_hash` column becomes `NOT NULL`;
* the rollback removes the `NOT NULL` constraint.

This preserves legacy account records while preventing accounts without valid credentials from authenticating until a password-recovery flow is available.

### Conclusion

This update closes the initial placeholder phase of GoList and documents the project as it currently exists: a modular Go API with PostgreSQL persistence, JWT authentication, persisted refresh tokens, list and item operations, and role-based authorization.

It also separates the product roadmap from the book’s structure, improves the accuracy of the API and architecture documentation, removes superseded code, fixes the user creation DTO naming error, and advances the database schema by removing legacy session storage and enforcing password credentials.


## 2026/07/23 - vol-02/cap12a

This update removes the deprecated server-side session authentication implementation after the adoption of the JWT and refresh-token authentication flow.

The application bootstrap was also reorganized to make dependency initialization clearer, separating repositories, domain services, application services, HTTP handlers, and authentication middleware into logical groups.

1. **cmd/main.go**

   * Reorganized imports according to the application, domain, infrastructure, and transport layers.
   * Refactored dependency initialization into a clearer sequence:

     * password and token infrastructure;
     * SQL repositories;
     * domain authorization components;
     * application services;
     * HTTP handlers;
     * authentication middleware.
   * Preserved the existing JWT token service and refresh-token service configuration.
   * Simplified the user service initialization by constructing it directly from the user repository and password hasher.
   * Kept list and item authorization centralized through the membership-based authorizer.
   * Improved the readability of the application composition root without changing the server startup behavior.

2. **internal/auth/application/session_service.go**

   * Removed the legacy `SessionService`.
   * Removed session login based on randomly generated opaque tokens.
   * Removed active-session validation and session revocation operations.
   * Removed the dependency on the deprecated `SessionRepository` abstraction.

3. **internal/auth/application/session_service_test.go**

   * Removed tests for opaque session creation.
   * Removed tests for credential authentication followed by persisted session generation.
   * Removed tests for active-session validation and revocation.
   * Removed the session-specific authentication and repository test doubles.

4. **internal/auth/application/session_token.go**

   * Removed random session-token generation using 32 cryptographically secure bytes.
   * Removed Base64 URL encoding for opaque session tokens.
   * Removed SHA-256 hashing of session tokens before persistence.

5. **internal/auth/application/session_token_test.go**

   * Removed tests covering session-token generation, encoding, randomness, and token length.
   * Removed tests covering deterministic SHA-256 session-token hashing.

6. **internal/auth/domain/session.go**

   * Removed the legacy `Session` domain entity.
   * Removed `CreateSessionDTO`.
   * Removed the `SessionRepository` interface and its create, lookup, and revoke operations.

7. **internal/auth/domain/errors.go**

   * Removed the obsolete `ErrSessionNotFound` domain error.
   * Retained the client authorization and invalid refresh-token errors used by the current authentication flow.

8. **internal/auth/domain/errors_test.go**

   * Removed assertions related to `ErrSessionNotFound`.
   * Preserved validation of the remaining authentication domain errors.

9. **internal/auth/infrastructure/session_repository.go**

   * Removed `SQLSessionRepository`.
   * Removed SQL persistence for opaque user sessions.
   * Removed queries for:

     * creating expiring sessions;
     * finding active, non-revoked sessions;
     * revoking sessions.
   * Removed translation of missing database rows into `ErrSessionNotFound`.

10. **internal/auth/infrastructure/session_repository_test.go**

    * Removed SQL mock tests for session creation.
    * Removed tests for active-session lookup and missing-session error translation.
    * Removed tests for session revocation.
    * Removed session repository test helpers and wrapped database error assertions.

11. **internal/auth/transport/session_cookie.go**

    * Removed creation of the `golist_session` HTTP cookie.
    * Removed cookie configuration for expiration, `HttpOnly`, `Secure`, and `SameSite` attributes.
    * Removed the helper used to clear the legacy session cookie.

12. **internal/auth/transport/session_middleware.go**

    * Removed cookie-based session authentication middleware.
    * Removed the `SessionValidator` transport interface.
    * Removed extraction and validation of the `golist_session` cookie.
    * Removed session-based population of the authenticated-user request context.
    * Removed session-specific unauthorized and internal-error response helpers.

13. **internal/auth/transport/session_middleware_test.go**

    * Removed tests for missing, empty, invalid, and valid session cookies.
    * Removed tests for session repository failures during middleware execution.
    * Removed the session validator test double.
    * Removed tests for setting and clearing session cookies.
    * Preserved tests for storing and retrieving `AuthenticatedUser` values from the request context.

### Conclusion

The legacy opaque-session and cookie-based authentication implementation has been removed from the application, including its application services, domain model, SQL repository, middleware, cookies, errors, and tests.

Authentication is now consolidated around the existing JWT access-token and refresh-token architecture, while the application bootstrap presents a clearer and more maintainable dependency initialization structure.


## 2026/07/22 - vol-02/cap11k

This change integrates the shopping list and item application layers into the HTTP server, replacing placeholder route handlers with transport handlers backed by concrete services and SQL repositories.

The update also introduces token-based authentication as an application-handler middleware. Protected routes now validate bearer tokens, store the authenticated user identity in the request context, and provide that identity to list and item handlers.

1. **cmd/main.go**

   * Added the list and item application, domain, infrastructure, and transport dependencies to the application bootstrap.
   * Instantiated the SQL repositories for shopping lists, memberships, and items using the configured database connection.
   * Created the list authorization service from the membership repository.
   * Initialized the list and item application services with their repositories and authorization dependency.
   * Created the list and item HTTP handlers.
   * Instantiated the authentication middleware using the existing token service.
   * Injected authentication and the new resource handlers into the HTTP server middleware configuration.

2. **cmd/server.go**

   * Extended `newMiddleware` to receive the authentication middleware and the list and item transport handlers.
   * Removed the previous route-group-level protection based on the shared mock authentication middleware.
   * Consolidated public and protected route registration through a single `routeGroup`.
   * Delegated authentication enforcement to the application-handler middleware registered for each protected endpoint.
   * Preserved the common HTTP middleware chain for request IDs, logging, panic recovery, and CORS.

3. **cmd/register_routes.go**

   * Added `registerProtected` to compose `AppHandler` functions with application-level middleware before adapting them to `http.Handler`.
   * Updated authenticated route registration to receive the authentication, list, and item handlers explicitly.
   * Replaced placeholder list routes with transport handler methods for:

     * listing shopping lists;
     * creating a shopping list;
     * retrieving a shopping list by ID.
   * Replaced placeholder item routes with transport handler methods for:

     * creating an item within a shopping list;
     * updating an item by ID.
   * Applied `Authentication.RequireUser` individually to every protected list and item route.
   * Removed the previous placeholder user, list, item, and commented debug route registrations from the authenticated route group.

4. **cmd/main_test.go**

   * Updated middleware construction tests for the expanded dependency list.
   * Expanded protected-route coverage to verify authentication enforcement for list and item endpoints.
   * Added checks that unauthenticated requests receive `401 Unauthorized` and the `WWW-Authenticate: Bearer` header.
   * Added a regression test confirming that `GET /users` is not automatically protected by the authentication middleware.
   * Verified that an unregistered public method returns `405 Method Not Allowed` without an authentication challenge.

5. **cmd/register_routes_test.go**

   * Updated public authentication route tests to support the new middleware constructor dependencies.
   * Preserved coverage for login, token refresh, and logout routes while allowing authentication and domain handlers to remain unset in public-route tests.

6. **internal/auth/transport/access_middleware.go**

   * Added the `TokenParser` interface to abstract access-token parsing and authenticated-user resolution.
   * Added the `Authentication` transport component and its constructor.
   * Implemented `RequireUser` as application-handler middleware.
   * Added strict bearer-token extraction from the `Authorization` header.
   * Rejected missing, malformed, duplicated, or unsupported authorization headers.
   * Used the token parser to resolve the authenticated user's UUID.
   * Stored the authenticated identity in the request context before invoking the protected handler.
   * Returned structured unauthorized application errors and added the `WWW-Authenticate: Bearer` response header when authentication fails.

7. **internal/auth/transport/access_middleware_test.go**

   * Added tests for missing bearer tokens, invalid schemes, empty tokens, repeated authorization headers, rejected tokens, and accepted tokens.
   * Verified that invalid authorization input does not invoke the token parser or protected handler.
   * Verified that accepted tokens are forwarded to the parser and the authenticated user is available to the next handler.
   * Confirmed that authentication failures produce unauthorized `AppError` values and the expected authentication challenge header.
   * Added coverage for retrieving a required authenticated user from the request context.

8. **internal/auth/transport/identity.go**

   * Added `CurrentUser` to retrieve an authenticated identity from a context.
   * Added `RequireCurrentUser` for handlers that require authentication to have already been established.
   * Added an explicit error when a protected handler is invoked without an authenticated user in its context.

9. **internal/lists/transport/http.go**

   * Added the HTTP transport layer for shopping lists.
   * Defined the `ListService` interface required by the transport handler.
   * Added request and response DTOs for shopping-list operations.
   * Added mapping from the shopping-list domain model to its JSON response representation.
   * Implemented the list creation handler:

     * retrieves the authenticated user;
     * decodes the JSON request body;
     * invokes the application service;
     * returns the created list with `201 Created`.
   * Implemented the list retrieval handler:

     * validates the list UUID from the route;
     * invokes the application service with the authenticated user;
     * returns the requested list with `200 OK`.
   * Implemented the list index handler:

     * loads all lists accessible to the authenticated user;
     * converts the domain collection to response DTOs;
     * returns the collection with `200 OK`.
   * Added bad-request errors for malformed request bodies and invalid list identifiers.
   * Forwarded application-service errors to the shared HTTP error handling flow.

10. **internal/lists/transport/http_test.go**

    * Added transport-level tests for creating, retrieving, and listing shopping lists.
    * Verified authenticated-user propagation from bearer-token middleware to the list service.
    * Verified request decoding, service arguments, HTTP status codes, and JSON response envelopes.
    * Added coverage for malformed JSON and invalid list UUIDs.
    * Confirmed that invalid input prevents application-service execution.
    * Verified that service errors are returned unchanged by the handlers.

11. **internal/items/transport/http.go**

    * Added the HTTP transport layer for shopping-list items.
    * Defined the `ItemService` interface required by the transport handler.
    * Added request DTOs for item creation and updates.
    * Added the item response DTO with identifiers, description, quantity, status, and timestamps.
    * Added mapping from the shopping-item domain model to its JSON response representation.
    * Implemented the item creation handler:

      * retrieves the authenticated user;
      * validates the parent list UUID;
      * decodes the request body;
      * invokes the item application service;
      * returns the created item with `201 Created`.
    * Implemented the item update handler:

      * retrieves the authenticated user;
      * validates the item UUID;
      * decodes description, quantity, and status;
      * builds an `UpdateItemInput`;
      * invokes the application service;
      * returns the updated item with `200 OK`.
    * Added bad-request errors for malformed JSON and invalid route identifiers.
    * Forwarded domain and application-service errors to the shared HTTP handling layer.

12. **internal/items/transport/http_test.go**

    * Added transport-level tests for item creation and updates.
    * Verified authenticated-user, list ID, item ID, description, quantity, status, and update-input propagation.
    * Verified successful response status codes and JSON data envelopes.
    * Added coverage for invalid list IDs, invalid item IDs, and malformed request bodies.
    * Confirmed that invalid input prevents application-service execution.
    * Verified that item-service errors are propagated unchanged.

13. **internal/shared/http/handler/middleware.go**

    * Added the `AppMiddleware` type for middleware operating on error-returning `AppHandler` functions.
    * Added `ChainApp` to compose application middleware in declaration order.
    * Enabled route-specific middleware composition before conversion to the standard HTTP handler interface.

14. **internal/shared/middleware/auth.go**

    * Removed the previous mock authentication middleware.
    * Removed hard-coded bearer-token validation and mock user lookup.
    * Removed the shared request-based authenticated-user representation and context helpers.
    * Replaced this temporary implementation with token parsing and identity handling in the authentication transport module.

15. **internal/shared/middleware/auth_test.go**

    * Removed tests associated with the deleted mock authentication implementation.
    * Superseded hard-coded token and mock-user tests with transport-level authentication tests based on the `TokenParser` abstraction.

16. **cmd/users.go**

    * Removed the obsolete commented-out placeholder implementation for user creation.
    * Retained the existing placeholder user listing and remaining user handlers.

17. **go.mod**

    * Promoted `github.com/golang-jwt/jwt/v5` from an indirect dependency to a direct dependency, reflecting its direct use by the authentication implementation.

### Conclusion

The server now exposes authenticated shopping-list and item operations through concrete transport handlers connected to application services, authorization rules, and SQL repositories.

Authentication has been moved from a hard-coded shared middleware into a token-driven transport component that integrates with the application-handler error model and propagates UUID-based user identities through request contexts.

The accompanying tests validate route protection, bearer-token handling, identity propagation, request validation, service interaction, and JSON responses across the new HTTP transport flow.


## 2026/07/22 - vol-02/cap11j

This update introduces the application layer for shopping lists and items, establishing authorization checks between users, list memberships, and permitted operations.

The change separates business orchestration from repository implementations, adds list-scoped authorization, expands repository capabilities, and standardizes forbidden and not-found application errors. The test suite was extended across domain, application, infrastructure, and integration layers.

1. **internal/lists/domain/authorizer.go**

   * Added the `Authorizer` domain service to validate whether a user has a membership with sufficient permission for an operation.
   * Used the existing membership repository and permission matrix to perform authorization.
   * Converted missing memberships and insufficient roles into `ErrPermissionDenied`.
   * Preserved unexpected membership repository errors.

2. **internal/lists/domain/authorizer_test.go**

   * Added unit tests for authorized operations, insufficient roles, unknown roles, and missing memberships.
   * Verified that authorization queries use the requested list and user identifiers.
   * Confirmed that unexpected repository errors are propagated unchanged.

3. **internal/lists/domain/errors.go**

   * Added `ErrPermissionDenied` to represent authorization failures within the lists domain.

4. **internal/lists/application/authorization.go**

   * Added the shared `CheckAuthorization` application helper.
   * Delegated permission validation to the lists domain authorizer.
   * Translated domain permission denials into forbidden `AppError` values with a user-facing message.
   * Preserved unexpected authorization errors without additional translation.

5. **internal/lists/application/service.go**

   * Added `ListService` to coordinate list-related application operations.
   * Added list creation through the list repository.
   * Added retrieval of a specific list with membership authorization and `PermissionListRead`.
   * Translated missing lists into not-found application errors.
   * Added listing of all shopping lists associated with a user membership.

6. **internal/lists/application/service_test.go**

   * Added tests for the authorization helper and list application service.
   * Covered successful list creation, retrieval, and membership-based listing.
   * Verified that repository errors remain available through error wrapping.
   * Confirmed that denied requests do not query list data after authorization fails.
   * Covered translation of missing lists and permission denials into application errors.

7. **internal/lists/domain/repository.go**

   * Extended `ListRepository` with `ListByMember`.
   * Added support for retrieving all shopping lists in which a user has a membership.

8. **internal/lists/infrastructure/list_repository.go**

   * Implemented `ListByMember` in `SQLListRepository`.
   * Added a membership join between `shopping_lists` and `memberships`.
   * Ordered returned lists by creation date and identifier.
   * Added contextual error wrapping for query execution, row scanning, and row iteration failures.

9. **internal/lists/infrastructure/list_repository_test.go**

   * Added SQL repository tests for membership-based list retrieval.
   * Covered multiple results, empty results, query failures, scanning failures, and iteration failures.
   * Verified list fields and SQL mock expectations.

10. **internal/lists/infrastructure/membership_repository.go**

    * Adjusted SQL query formatting for membership lookup without changing its behavior.

11. **internal/items/application/service.go**

    * Added `ItemService` to coordinate item creation and updates.
    * Added authorization checks before creating items using `PermissionItemCreate`.
    * Added authorization checks before updating items using `PermissionItemUpdate`.
    * Ensured update authorization is evaluated against the list that owns the persisted item.
    * Added an `UpdateItemInput` structure containing description, quantity, and status.
    * Translated missing items into not-found application errors.
    * Prevented repository mutation calls when authorization fails.

12. **internal/items/application/service_test.go**

    * Added unit tests for item service construction, creation, and updates.
    * Covered editor authorization and viewer denial for item operations.
    * Verified that repository arguments are forwarded correctly.
    * Confirmed that denied operations do not invoke repository mutations.
    * Covered missing items, items belonging to another list, authorization repository failures, and persistence failures.
    * Added repository and membership stubs for isolated application-layer tests.

13. **internal/items/domain/repository.go**

    * Updated the `Create` contract to receive the item description and quantity directly.
    * Removed the unused user identifier from item creation.
    * Added `FindByID` to the item repository contract.

14. **internal/items/infrastructure/sql_repository.go**

    * Updated item creation to persist the supplied description and quantity.
    * Added `FindByID` to load an item together with its owning list and current state.
    * Translated missing database rows into `ErrItemNotFound`.
    * Added contextual wrapping for unexpected item lookup errors.
    * Retained the shared item error translation helper for existing repository operations.

15. **internal/items/infrastructure/sql_repository_test.go**

    * Added tests for item lookup by identifier.
    * Verified that retrieved items include their associated list identifier.
    * Covered missing items and unexpected query failures.
    * Updated item creation tests to use the new description and quantity repository contract.

16. **internal/integration/sql_repositories_test.go**

    * Updated the integrated item creation flow to use the revised repository signature.
    * Added an integration test proving that authorization is scoped independently to each shopping list.
    * Verified that a list owner can access their own list but cannot access a list owned by another user.

17. **internal/shared/errors/error.go**

    * Added the `NewForbidden` constructor for creating standardized forbidden application errors.
    * Associated forbidden errors with `ErrCodeForbidden`, a user-facing message, and the original cause.

18. **internal/shared/errors/error_test.go**

    * Added coverage for the forbidden application error constructor.
    * Verified the expected error code, message, and wrapped cause.

### Conclusion

This change establishes the application-service layer for lists and items and introduces list-scoped authorization based on memberships, roles, and permissions.

Repository contracts and SQL implementations now provide the data required to authorize item updates and retrieve lists by membership. Authorization, not-found handling, and forbidden responses are consistently represented through domain and application errors.

The expanded unit and integration tests verify successful operations, denied access, repository failures, and isolation between different shopping lists.


## 2026/07/22 - vol-02/cap11i

This change reorganizes the list infrastructure repositories by separating list and membership persistence into dedicated files.

The refactor preserves the existing repository behavior while improving the organization and responsibility boundaries of the infrastructure package. The corresponding tests were also separated to follow the new repository structure.

1. **internal/lists/infrastructure/list_repository.go**

   * Renamed `sql_repository.go` to `list_repository.go`.
   * Kept the SQL repository implementation responsible for list persistence.
   * Removed the membership repository implementation from the list repository file.
   * Preserved the existing list error translation behavior.

2. **internal/lists/infrastructure/list_repository_test.go**

   * Renamed `sql_repository_test.go` to `list_repository_test.go`.
   * Kept the tests related to the list repository in the renamed file.
   * Removed the membership repository test suite from the list repository tests.

3. **internal/lists/infrastructure/membership_repository.go**

   * Added a dedicated file for `SQLMembershipRepository`.
   * Moved the constructor and `domain.MembershipRepository` interface assertion into the new file.
   * Moved the `Find` implementation used to retrieve memberships by list and user identifiers.
   * Preserved the translation of `sql.ErrNoRows` into `domain.ErrMembershipNotFound`.
   * Preserved contextual wrapping for database and row-scanning errors.

4. **internal/lists/infrastructure/membership_repository_test.go**

   * Added a dedicated test file for `SQLMembershipRepository`.
   * Moved the successful membership lookup test into the new test suite.
   * Preserved coverage for memberships that are not found.
   * Preserved coverage for database access failures and row-scanning errors.
   * Continued validating all SQL mock expectations.

### Conclusion

The lists infrastructure now separates list and membership repositories into dedicated implementation and test files.

This refactor improves module organization and repository responsibility boundaries without changing the existing persistence behavior or error-handling guarantees.


## 2026/07/22 - vol-02/cap11h

A new authorization layer was added to map membership roles to the operations they are allowed to perform. The implementation centralizes permission definitions, making future authorization checks consistent and easy to maintain.

Automated tests were also added to validate every supported role, denied operations, and invalid input scenarios.

### 1. Permission model

A new `Permission` type was introduced to represent every action that can be performed within a shopping list.

The implementation defines permissions for both list management and item management, including reading, creating, updating, and deleting resources.

### 2. Role-to-permission mapping

A centralized permission table was implemented through `permissionsByRole`.

Each membership role now exposes a clear set of allowed operations:

- **Viewer**
  - Read lists
  - Read items

- **Editor**
  - Read lists
  - Read items
  - Create items
  - Update items
  - Delete items

- **Owner**
  - Full access to lists
  - Full access to items

This mapping makes authorization rules explicit and avoids scattered permission checks throughout the application.

### 3. Authorization helper

The new `Allow()` function was introduced to verify whether a membership role grants a specific permission.

The implementation uses the standard library `slices.Contains`, providing a simple and expressive authorization mechanism that can be reused by handlers, services, and future middleware.

### 4. Unit tests

Comprehensive unit tests were added for the permission system.

The test suite validates:

- allowed permissions for each role;
- denied operations;
- unknown membership roles;
- unknown permissions.

These tests ensure the authorization matrix behaves correctly and protect against future regressions.

### Conclusion

This chapter establishes the authorization foundation of the GoList domain model by introducing a centralized permission system based on membership roles. The implementation improves maintainability, simplifies future access control logic, and provides a solid base for protecting application resources as new features are introduced.


## 2026/07/22 - vol-02/cap11g

This change set introduces persistent refresh-token authentication to the GoList API, extending the existing JWT login flow with token renewal and logout capabilities.

The implementation adds the refresh-token domain model, application service, PostgreSQL repository, database migration, HTTP endpoints, runtime configuration, and dependency injection. It also expands unit and integration coverage for authentication, sessions, repositories, routing, configuration, and shared HTTP responses.

The API and Swagger documentation were updated to describe the complete authentication lifecycle, while a dedicated test environment and Makefile target were added for PostgreSQL integration tests.

### Authentication flow

1. **`internal/auth/domain`**

   * Added the `RefreshToken` entity with user, client, creation, expiration, and optional revocation data.
   * Added `CreateRefreshTokenDTO` for persistence operations.
   * Added the `RefreshTokenRepository` interface with create, active-token lookup, and revocation operations.
   * Added `ErrInvalidRefreshToken` to represent unknown, expired, or revoked refresh credentials.
   * Changed `Session.RevokedAt` from `time.Time` to `*time.Time` so active sessions can represent a database `NULL` value.
   * Added tests covering initialization and messages of the authentication domain errors.

2. **`internal/auth/application/refresh_token.go`**

   * Added `RefreshTokenService` to manage refresh-token issuance, authentication, and revocation.
   * Added cryptographically secure generation of 32-byte opaque refresh tokens encoded with Base64 URL encoding.
   * Added SHA-256 hashing so only token hashes are persisted.
   * Added configurable token lifetime and UTC expiration calculation.
   * Added `RefreshTokenResult` and `RefreshIdentity` application models.
   * Added validation for empty refresh tokens and propagation of repository failures.
   * Kept revocation idempotent when an empty token is supplied.

3. **`internal/auth/application/service.go`**

   * Extended `AuthService` with the `RefreshTokens` dependency.
   * Updated login to issue both an access token and a refresh token.
   * Expanded `LoginResult` with the refresh-token value.
   * Added `Refresh` to authenticate a refresh token and issue a new access token for the stored user and client.
   * Translated invalid refresh credentials into an unauthorized application error.
   * Added `Logout` to revoke the supplied refresh token.
   * Added contextual error wrapping for refresh-token issuance, authentication, access-token renewal, and revocation failures.

4. **`internal/auth/application` tests**

   * Added comprehensive tests for refresh-token generation, hashing, persistence, expiration, authentication, and revocation.
   * Expanded `AuthService` tests to verify refresh-token issuance during login.
   * Added tests for successful and failed access-token renewal.
   * Added tests for logout and refresh-token revocation failures.
   * Added tests for the existing session service, including login, validation, revocation, token generation, and hashing behavior.
   * Added stubs that record token, user, client, and repository interactions.

### Persistence and database schema

5. **`internal/auth/infrastructure/refresh_token_repository.go`**

   * Added `SQLRefreshTokenRepository` implementing the refresh-token repository contract.
   * Added insertion of token hashes with user, client, and expiration data.
   * Added lookup restricted to non-revoked and non-expired tokens.
   * Translated missing rows into `ErrInvalidRefreshToken`.
   * Added idempotent revocation through an update restricted to active tokens.
   * Added contextual wrapping for database insert, query, and update failures.

6. **`migrations/000006_create_refresh_tokens.*.sql`**

   * Added the `refresh_tokens` table.
   * Used the token hash as the primary key instead of storing the original credential.
   * Added the user foreign key with cascade deletion.
   * Added client, creation, expiration, and nullable revocation fields.
   * Added a constraint requiring expiration after creation.
   * Added indexes for user and expiration lookups.
   * Added the corresponding rollback migration.

7. **`internal/auth/infrastructure` tests**

   * Added SQL mock coverage for refresh-token creation, active-token retrieval, invalid-token translation, revocation, idempotency, and database failures.
   * Added SQL mock coverage for the existing session repository.
   * Verified support for nullable session revocation timestamps.

8. **`internal/integration/sql_repositories_test.go`**

   * Added an end-to-end PostgreSQL test for the refresh-token repository.
   * Verified creation and retrieval of active tokens.
   * Verified rejection of expired and revoked tokens.
   * Verified idempotent revocation.
   * Added coverage confirming that deleting a user cascades to their refresh-token records.

### HTTP transport and routing

9. **`internal/auth/transport/http.go`**

   * Expanded the login response with `refresh_token`.
   * Added shared request data for refresh and logout operations.
   * Added the refresh handler returning a new Bearer access token and remaining lifetime.
   * Added protection against negative `expires_in` values.
   * Added the logout handler returning `204 No Content` after revocation.
   * Added bad-request handling for malformed refresh and logout request bodies.

10. **`cmd/register_routes.go`**

* Registered `POST /auth/refresh` as a public authentication endpoint.
* Registered `POST /auth/logout` as a public authentication endpoint.
* Kept both operations outside the access-token authentication middleware because they use the refresh token as the user credential.

11. **`cmd/main.go`**

* Instantiated the SQL refresh-token repository.
* Created the refresh-token service using the configured refresh lifetime.
* Injected the refresh-token service into `AuthService`.

12. **`cmd/register_routes_test.go`**

* Updated login route tests to expect access and refresh tokens.
* Added route-level coverage for the public refresh endpoint.
* Verified that refresh preserves the user and client associated with the stored credential.
* Added route-level coverage for logout and its `204 No Content` response.
* Added refresh-token stubs for issuance, authentication, and revocation interactions.

13. **`internal/auth/transport/http_test.go`**

* Updated login handler tests to validate the refresh token in the response envelope.
* Added refresh-handler tests for malformed JSON, successful renewal, invalid credentials, internal failures, and expired access-token results.
* Added logout-handler tests for successful revocation, malformed JSON, and repository failures.
* Updated real-service and helper setups to inject the new refresh-token dependency.
* Extended token issuer stubs to record both user and client identifiers.

### Configuration and environment

14. **`.env.dev.example`, `.env.stag.example`, and `.env.prod.example`**

* Added `JWT_REFRESH_TTL_SECONDS`.
* Configured the example refresh-token lifetime as 172800 seconds, equivalent to 48 hours.

15. **`.env.test.example`**

* Added a complete example environment dedicated to integration tests.
* Configured an isolated PostgreSQL database on port 5435.
* Added `GOLIST_TEST_DATABASE_URL` for explicit test-database selection.
* Included database pool, application, CORS, and JWT configuration.
* Added a test-specific refresh-token lifetime and client identifier.

16. **`internal/bootstrap`**

* Added `RefreshTTL` to `JWTConfig`.
* Loaded `JWT_REFRESH_TTL_SECONDS` with a default value of 172800 seconds.
* Added validation requiring a positive refresh-token lifetime.
* Expanded configuration tests for explicit values, defaults, invalid numeric values, zero values, and negative values.
* Updated valid test configurations to include the refresh-token lifetime.

17. **`Makefile`**

* Added `TEST_ENV_FILE`, defaulting to `.env.test`.
* Added the `test-integration` target.
* Added validation that the test environment file exists before execution.
* Exported variables from `.env.test` and ran the integration package without test caching.
* Included the new target in the phony target list.

18. **`README.md`**

* Added instructions for running unit tests.
* Documented creation of `.env.test` from the example file.
* Added commands for starting the isolated PostgreSQL service and running integration tests.
* Documented that `GOLIST_TEST_DATABASE_URL` must point exclusively to a test database.
* Explained the per-test isolated schema strategy.

### API documentation

19. **`docs/api.md` and `docs/api.en.md`**

* Updated login documentation to require `client_id`.
* Documented the allowed-client validation error.
* Updated login examples and responses to include the refresh token.
* Added documentation for `POST /auth/refresh`.
* Added documentation for `POST /auth/logout`.
* Documented invalid, expired, and revoked refresh-token behavior.
* Clarified that logout is idempotent and returns no response body.

20. **`docs/swagger/openapi.yaml`**

* Added `client_id` to the login request schema and examples.
* Added `refresh_token` to the login response schema and examples.
* Added the unauthorized-client login error example.
* Added OpenAPI operations for refresh and logout.
* Added `RefreshRequest` and `RefreshResponse` component schemas.
* Documented the expected success and error responses for both new endpoints.

21. **`docs/pendencias.md`**

* Added a planned client-application authentication mechanism using `client_id` and an application token.
* Documented the current limitation that `client_id` identifies but does not authenticate the calling application.
* Described persistence, middleware, transport, rotation, revocation, and client-matching requirements for a future app-token implementation.
* Documented security limitations for public mobile, browser, and Swagger clients.
* Added completion criteria for client authentication.
* Added a separate pending design for refresh-token rotation and reuse detection.
* Documented token families, single-use renewal, concurrency control, rollback behavior, and family revocation requirements.

### Additional test coverage

22. **`cmd/main_test.go`**

* Added a subprocess test confirming that invalid command-line flags terminate the application with exit code 1.
* Added direct coverage for the simulated panic handler.

23. **`internal/auth/transport/session_middleware_test.go`**

* Added tests for session-cookie authentication.
* Covered missing, empty, unknown, valid, and repository-failure session states.
* Verified authenticated-user propagation through the request context.
* Added tests for setting secure session cookies and clearing expired cookies.

24. **`internal/shared/http/response/response_test.go`**

* Added coverage for successful data-envelope serialization.
* Verified status code and JSON content type behavior.
* Added coverage ensuring marshal failures occur before response headers or body are written.
* Added coverage for response-writer failures.

### Conclusion

The API now supports a persistent authentication lifecycle with access-token issuance, refresh-based renewal, and idempotent logout. Refresh credentials are generated securely, stored only as hashes, associated with users and clients, and validated against expiration and revocation state.

The change integrates the new flow across the domain, application, infrastructure, transport, routing, configuration, migrations, and documentation layers. Expanded unit and PostgreSQL integration tests provide coverage for the new behavior and related session and HTTP infrastructure.


## 2026/07/21 - vol-02/cap11f

This update introduces client identification and allowlisting into the JWT authentication flow. Login requests now declare the client application requesting access, and access tokens are issued only for clients explicitly configured by the API.

The change extends environment configuration, JWT claims, token issuance and validation, HTTP transport, application services, and automated tests. It also adds protections against unknown clients without exposing the configured allowlist in API responses.

1. **Environment example files**

   * Added the `JWT_CLIENT_IDS` variable to the development, staging, and production environment examples.
   * Configured `golist-mobile` and `golist-swagger` as the example allowed JWT clients.
   * Added JWT configuration sections to the staging and production examples.
   * Added descriptive sections for database and connection-pool settings.
   * Changed the active development CORS origin from `http://localhost:5173` to `http://localhost:8081`, while retaining the previous origin as a commented reference.

2. **`internal/bootstrap/config.go`**

   * Extended `JWTConfig` with the `ClientIDs` allowlist.
   * Added validation requiring at least one configured JWT client.
   * Rejected empty client identifiers.
   * Added duplicate detection after trimming surrounding whitespace.
   * Added explicit configuration errors for missing, empty, or duplicated client IDs.

3. **`internal/bootstrap/bootstrap.go`**

   * Loaded allowed clients from the comma-separated `JWT_CLIENT_IDS` environment variable.
   * Normalized configured client identifiers by trimming whitespace.
   * Passed the resulting client allowlist into the JWT configuration used by the application.

4. **`internal/bootstrap/bootstrap_test.go` and `internal/bootstrap/config_test.go`**

   * Updated configuration fixtures and environment helpers to include `JWT_CLIENT_IDS`.
   * Verified loading and normalization of comma-separated client identifiers.
   * Added coverage for missing, empty, and duplicated JWT clients.
   * Updated production, development, and environment-precedence tests to provide the required client configuration.

5. **`cmd/main.go`**

   * Passed the configured JWT client allowlist to `TokenServiceConfig`.
   * Integrated client validation into the token service initialized during application startup.

6. **`internal/auth/domain/errors.go`**

   * Added `ErrClientNotAllowed` as the domain error returned when token issuance is requested for a client outside the configured allowlist.

7. **`internal/auth/infrastructure/access_claims.go`**

   * Introduced a dedicated `AccessClaims` type for JWT access tokens.
   * Added the `client_id` custom claim alongside the standard registered JWT claims.
   * Added a constructor that consistently initializes issuer, subject, audience, issue time, expiration time, and client identity.

8. **`internal/auth/infrastructure/token_service.go`**

   * Extended `TokenServiceConfig` and `TokenService` to store the allowed client identifiers.
   * Copied the provided client slice during service initialization to prevent external mutation.
   * Added client allowlist verification using `slices.Contains`.
   * Updated token issuance to require a client ID.
   * Rejected token requests for empty or unknown clients with `ErrClientNotAllowed`.
   * Included the validated client ID in newly issued access-token claims.
   * Updated token parsing to reject otherwise valid tokens whose `client_id` is missing or no longer allowed.
   * Moved access-claim construction into the dedicated claims module.

9. **`internal/auth/infrastructure/access_claims_test.go` and `internal/auth/infrastructure/token_service_test.go`**

   * Added direct tests for access-claim construction and registered claim values.
   * Verified that issued tokens contain the expected client identifier.
   * Added tests for unknown and empty clients during token issuance.
   * Added parsing tests for tokens with missing or unauthorized client identifiers.
   * Verified defensive copying of configured client IDs.
   * Updated existing token-service fixtures to include allowed clients.

10. **`internal/auth/application/service.go`**

    * Extended the `TokenIssuer` contract and `AuthService.Login` method to receive the requesting client ID.
    * Forwarded the client identity from the login workflow to token issuance.
    * Converted `ErrClientNotAllowed` into an unauthorized application error with the public message `client not allowed`.
    * Preserved wrapping of the domain error for internal inspection.

11. **`internal/auth/application/service_test.go`**

    * Updated authentication-service tests to provide client identifiers.
    * Verified propagation of the client ID to the token issuer.
    * Added coverage for converting an unauthorized client into an `AppError` with the unauthorized error code.
    * Confirmed that the resulting application error retains the original domain error.

12. **`internal/auth/transport/http.go`**

    * Added the `client_id` field to the login request DTO.
    * Forwarded the client identifier from the decoded HTTP request into the authentication application service.

13. **`internal/auth/transport/http_test.go`**

    * Updated login request payloads to include `client_id`.
    * Verified that the HTTP handler forwards the requested client to the token issuer.
    * Added an unauthorized-client scenario returning HTTP `401 Unauthorized`.
    * Verified that rejected-client responses do not disclose the configured client allowlist.
    * Updated the integration-style login test to configure and use an allowed client.

14. **`cmd/register_routes_test.go`**

    * Updated the public login route test to include the Swagger client identifier.
    * Extended the route-level token issuer stub to receive and record the client ID.
    * Verified that the route forwards `golist-swagger` through the complete login flow.

15. **`coverage.out`**

    * Added the generated Go test coverage profile containing execution data for application, infrastructure, transport, bootstrap, middleware, repository, and command packages.

### Conclusion

The authentication flow now binds each access token to an explicitly allowed client application. Unknown or missing clients are rejected during issuance, while token validation also ensures that the embedded client remains authorized.

This establishes a configurable client allowlist across all application environments and adds test coverage from configuration loading through the HTTP login endpoint, without exposing allowed client identifiers in error responses.


## 2026/07/21 - vol-02/cap11e

This update introduces the initial API documentation structure for GoList, covering the currently operational user registration and authentication endpoints.

The change set adds bilingual Markdown documentation, an OpenAPI specification, and a containerized Swagger UI environment. It also records the current CORS limitation that prevents the web frontend and Swagger UI from being authorized simultaneously during development.

1. **Makefile**

   * Added `swagger-up` to start the Swagger UI service and expose it at `http://localhost:8081`.
   * Added `swagger-down` to stop and remove the Swagger UI container.
   * Added `swagger-logs` to follow the service logs.
   * Registered the new Swagger commands as phony targets.

2. **docker-compose.yml**

   * Added a `swagger-ui` service based on `swaggerapi/swagger-ui:v5.31.0`.
   * Exposed the Swagger UI locally through `127.0.0.1:8081`.
   * Mounted `docs/swagger/openapi.yaml` inside the container in read-only mode.
   * Configured Swagger UI to load the mounted OpenAPI specification automatically.
   * Assigned the service to the `docs` profile so it is not started with the project’s default services.

3. **docs/swagger/openapi.yaml**

   * Added the initial OpenAPI 3.0.3 specification for the GoList API.
   * Documented the local API server with a configurable port.
   * Added `Users` and `Auth` operation groups.
   * Documented `POST /users`, including:

     * request body and validation constraints;
     * successful user creation response;
     * invalid JSON and validation errors;
     * duplicate email conflicts;
     * internal server errors.
   * Documented `POST /auth/login`, including:

     * credentials request body;
     * Bearer token response;
     * invalid request errors;
     * invalid credential responses;
     * the `WWW-Authenticate` response header;
     * internal server errors.
   * Added reusable schemas for user creation, public user data, login data, standard error envelopes, and field validation errors.
   * Added reusable definitions for the `X-Request-ID` request and response headers.
   * Registered the standard API error codes currently represented by the application.

4. **docs/swagger/README.md**

   * Added instructions for viewing the OpenAPI specification through the local Swagger UI service.
   * Documented the Makefile commands used to start, inspect, and stop Swagger UI.
   * Added an alternative workflow using the web-based Swagger Editor.
   * Clarified the current documentation scope and the standard success, error, and request ID conventions.
   * Documented that the Swagger container does not modify the Go application or introduce application dependencies.

5. **docs/api.md**

   * Added functional API documentation in Portuguese.
   * Documented the local base URL and the currently supported endpoints.
   * Described the standard `data` success envelope and `error` failure envelope.
   * Documented `X-Request-ID` propagation and its optional presence in error bodies.
   * Added request, response, validation, error, and `curl` examples for user registration.
   * Added request, response, error, authentication header, and `curl` examples for login.
   * Listed the standard error codes used by the API.
   * Added references to the OpenAPI specification and Swagger usage guide.

6. **docs/api.en.md**

   * Added an English version of the functional API documentation.
   * Mirrored the documented contracts, validation rules, response envelopes, errors, and command-line examples from the Portuguese documentation.
   * Added English references to the OpenAPI specification and Swagger guide.

7. **docs/pendencias.md**

   * Added a project pending-items document.
   * Recorded the current limitation of supporting only one configured CORS origin through `ALLOWED_ORIGIN`.
   * Documented the impact of switching authorization between the web frontend and Swagger UI.
   * Clarified that native mobile applications are not affected by browser CORS enforcement.
   * Proposed support for an explicit list of allowed origins through an `ALLOWED_ORIGINS` configuration.
   * Defined planned bootstrap, middleware, environment documentation, and test changes.
   * Added completion criteria for multiple origins, preflight requests, unauthorized origins, and requests without an `Origin` header.

8. **README.md**

   * Expanded the documentation index with links to the Portuguese and English API references.
   * Added references to the OpenAPI specification and Swagger usage guide.

### Conclusion

GoList now provides an initial, executable API documentation environment for user registration and login. Developers can inspect the contracts in Markdown or interact with them through a locally hosted Swagger UI.

The update also makes the current single-origin CORS limitation explicit and defines the expected direction for supporting the frontend and API documentation interface simultaneously.


## 2026/07/20 - vol-02/cap11d

Implemented the initial JWT-based authentication flow for the GoList API, introducing access-token generation, validation, login handling, and the required environment configuration.

The change integrates the authentication module with the existing user service and HTTP server composition, exposes a public login endpoint, and standardizes invalid credentials as unauthorized application errors.

Comprehensive unit and integration tests were added across configuration, token infrastructure, application services, HTTP transport, and route registration.

1. **`.env.dev.example`**

   * Organized the environment variables into database, connection-pool, and JWT configuration groups.
   * Added the JWT secret, issuer, audience, and access-token lifetime variables.
   * Defined the expected Base64 representation for the JWT signing secret.
   * Preserved the existing database and connection-pool configuration while improving its documentation.

2. **`internal/bootstrap/config.go`**

   * Added the `JWTConfig` structure with signing secret, issuer, audience, and access-token lifetime settings.
   * Included JWT configuration in the main application `Config`.
   * Added validation requiring:

     * a signing secret with at least 32 bytes;
     * a non-empty issuer;
     * a non-empty audience;
     * a positive access-token lifetime.
   * Integrated JWT validation into the general application configuration validation flow.

3. **`internal/bootstrap/bootstrap.go`**

   * Added Base64 decoding for the `JWT_SECRET_BASE64` environment variable.
   * Added loading of JWT issuer, audience, and access-token TTL values.
   * Configured a default access-token lifetime of 900 seconds.
   * Populated the new JWT configuration section during application bootstrap.
   * Returned explicit configuration errors when the signing secret cannot be decoded or the JWT lifetime is invalid.

4. **`internal/bootstrap/bootstrap_test.go` and `internal/bootstrap/config_test.go`**

   * Added JWT environment variables to the isolated configuration-test environment.
   * Added reusable valid JWT test settings for the secret, issuer, and audience.
   * Extended temporary environment-file helpers to provide required JWT values by default.
   * Added tests covering:

     * invalid Base64 secrets;
     * decoded secrets shorter than 32 bytes;
     * non-numeric access-token TTL values;
     * zero and negative TTL values;
     * configured and default token lifetimes;
     * loading the decoded secret, issuer, and audience;
     * validation of each required JWT configuration field.
   * Updated existing valid configuration fixtures to include JWT settings.

5. **`internal/auth/infrastructure/token_service.go`**

   * Added a JWT token service based on `github.com/golang-jwt/jwt/v5`.
   * Added constructor validation for the signing secret, issuer, audience, and token lifetime.
   * Copied the supplied secret into the service to prevent later mutation of the original byte slice.
   * Added HS256 access-token generation using registered JWT claims.
   * Included issuer, subject, audience, issued-at, and expiration claims.
   * Used the authenticated user UUID as the token subject.
   * Returned both the signed token and its expiration timestamp.
   * Added token parsing and validation with:

     * an explicit HS256 algorithm restriction;
     * required issuer and audience values;
     * mandatory expiration;
     * issued-at validation;
     * a 30-second clock-skew allowance.
   * Added `ErrInvalidToken` as the normalized error returned for malformed, expired, invalid, or unsupported tokens.
   * Parsed validated token subjects back into user UUID values.

6. **`internal/auth/infrastructure/token_service_test.go`**

   * Added constructor tests for valid and invalid token-service configurations.
   * Verified that the service protects its secret from mutations to the original input slice.
   * Added token-generation tests covering all registered claims and expiration calculations.
   * Verified that issuing and parsing a token returns the original user identifier.
   * Added parsing tests for:

     * valid tokens;
     * expired tokens;
     * invalid signatures;
     * incorrect issuers and audiences;
     * missing expiration claims;
     * missing and malformed subjects;
     * malformed token strings;
     * unsupported signing algorithms;
     * expiration and issued-at values inside and outside the configured clock-skew allowance.

7. **`internal/auth/application/service.go`**

   * Added the authentication application service responsible for login operations.
   * Defined the `CredentialAuthenticator` and `TokenIssuer` interfaces required by the service.
   * Added `LoginResult` to return the generated access token and expiration timestamp.
   * Implemented credential authentication through the existing user service.
   * Converted invalid credentials into a standardized unauthorized application error.
   * Ensured that access tokens are issued only after successful authentication.
   * Wrapped token-generation failures with contextual error information.

8. **`internal/auth/application/session_service.go`**

   * Reused the shared `CredentialAuthenticator` interface introduced by the authentication service.
   * Removed the duplicate interface declaration from the session service.
   * Kept session authentication and token-based login dependent on the same credential-authentication abstraction.

9. **`internal/auth/application/service_test.go`**

   * Added tests for successful login and token issuance.
   * Verified that credentials are forwarded correctly to the authenticator.
   * Verified that the authenticated user ID is passed to the token issuer.
   * Added tests ensuring invalid credentials become unauthorized application errors while preserving the original wrapped error.
   * Verified that token issuance is skipped when authentication fails.
   * Added tests for unexpected authentication failures and contextual wrapping of token-issuance errors.

10. **`internal/auth/transport/http.go`**

    * Added the HTTP transport layer for authentication.
    * Added the login request DTO containing email and password.
    * Added the login response DTO containing:

      * `access_token`;
      * `token_type`;
      * `expires_in`.
    * Implemented JSON request decoding for login requests.
    * Returned bad-request application errors for malformed request bodies.
    * Delegated authentication to the authentication application service.
    * Returned successful login results through the standard data response envelope.
    * Defined the token type as `Bearer`.
    * Calculated the remaining token lifetime in seconds and prevented negative `expires_in` values.

11. **`internal/auth/transport/http_test.go`**

    * Added tests for malformed login request bodies.
    * Verified successful login responses and the standard data envelope.
    * Verified forwarding of email and password credentials.
    * Confirmed that token responses do not expose password or password-hash fields.
    * Added tests for internal service failures.
    * Verified that expired token results return an `expires_in` value of zero.
    * Added invalid-credentials tests covering:

      * HTTP 401 responses;
      * the `UNAUTHORIZED` error code;
      * the public error message;
      * the `WWW-Authenticate: Bearer` challenge.
    * Added an integration-style test using the real bcrypt user service and JWT token service.
    * Verified that the token produced by the HTTP login flow contains the authenticated user ID.

12. **`cmd/main.go`**

    * Initialized the JWT token service using the bootstrap configuration.
    * Added fatal startup handling for invalid token-service configuration.
    * Composed the authentication application service from the existing user service and the JWT token service.
    * Created the authentication HTTP handler.
    * Injected the user and authentication handlers into the middleware and routing composition.

13. **`cmd/server.go`**

    * Extended `newMiddleware` to receive the authentication handler.
    * Forwarded the authentication handler to public route registration.
    * Preserved the separation between public and authenticated route groups.
    * Kept common and protected middleware composition unchanged while enabling authentication routes to participate in the server setup.

14. **`cmd/register_routes.go`**

    * Extended public route registration to receive the authentication handler.
    * Registered `POST /auth/login` as a public endpoint.
    * Connected the login endpoint to the shared error-aware HTTP handler adapter.
    * Preserved `POST /users` as the existing public user-registration route.

15. **`cmd/register_routes_test.go`**

    * Added a route-level test confirming that `POST /auth/login` is publicly accessible.
    * Verified that the route does not receive the authentication challenge applied to protected endpoints.
    * Verified that login credentials reach the authentication service.
    * Confirmed that the endpoint returns the standard data envelope with the access token and Bearer token type.
    * Added route-specific stubs for user authentication, token issuance, user persistence, and password hashing.

16. **`cmd/main_test.go`**

    * Updated middleware-construction tests for the additional authentication-handler dependency.
    * Preserved coverage for common middleware behavior and protected-route enforcement.

17. **`internal/shared/errors/error.go` and `internal/shared/errors/error_test.go`**

    * Added the `NewUnauthorized` application-error constructor.
    * Associated unauthorized errors with the existing `ErrCodeUnauthorized` code.
    * Preserved the original cause for error unwrapping and inspection.
    * Extended constructor tests to cover unauthorized errors.

18. **`internal/users/transport/http.go`**

    * Removed the login request DTO from the users transport package.
    * Moved authentication-specific HTTP contracts into the new authentication transport module.
    * Kept user transport focused on user-related requests and responses.

19. **`go.mod` and `go.sum`**

    * Added `github.com/golang-jwt/jwt/v5` version `v5.3.1`.
    * Updated module checksums for the JWT dependency.

### Conclusion

This change establishes the first complete access-token login flow for GoList. Clients can now authenticate through a public endpoint and receive signed HS256 JWTs containing validated identity, issuer, audience, issuance, and expiration claims.

Authentication responsibilities are separated across application, infrastructure, and HTTP transport layers, while configuration and dependency composition remain centralized in the bootstrap and server packages.

The extensive test coverage validates configuration failures, credential handling, token security rules, HTTP responses, public routing behavior, and integration with the existing user authentication service.


## 2026/07/20 - vol-02/cap11c

Implemented the session-based authentication foundation for GoList, covering the application, domain, infrastructure, and HTTP transport layers.

The change introduces secure session token generation, persistent session storage, session validation and revocation, cookie management, and middleware for authenticating requests through an HTTP-only session cookie.

1. **internal/auth/application/session_service.go**

   * Added the `SessionService` application service to coordinate session authentication operations.
   * Introduced the `CredentialAuthenticator` interface to decouple credential validation from session management.
   * Added the login flow, which:

     * authenticates the supplied email and password;
     * generates a cryptographically secure session token;
     * hashes the token before persistence;
     * calculates the session expiration time;
     * creates the session through the domain repository.
   * Added session validation based on the hashed token and the current time.
   * Added session revocation using the token hash and revocation timestamp.
   * Added injectable clock and session lifetime dependencies to support deterministic session behavior.

2. **internal/auth/application/session_token.go**

   * Added secure session token generation using 32 bytes from `crypto/rand`.
   * Encoded generated tokens with URL-safe Base64 without padding.
   * Wrapped token-generation failures with operation-specific context.
   * Added SHA-256 hashing for session tokens so raw credentials do not need to be stored in the database.

3. **internal/auth/domain/errors.go**

   * Added `ErrSessionNotFound` as the domain error returned when no active session matches the provided token.

4. **internal/auth/domain/session.go**

   * Added the `Session` domain model with user, creation, expiration, and revocation information.
   * Added `CreateSessionDTO` to represent the data required when persisting a new session.
   * Added the `SessionRepository` contract with operations for:

     * creating sessions;
     * locating active sessions;
     * revoking sessions.
   * Kept session persistence abstractions within the domain layer, independent of the SQL implementation.

5. **internal/auth/infrastructure/session_repository.go**

   * Added `SQLSessionRepository` as the SQL implementation of `domain.SessionRepository`.
   * Added a constructor receiving the application database connection.
   * Added a compile-time assertion ensuring the repository satisfies the domain contract.
   * Implemented session creation with database-generated creation and revocation fields returned to the caller.
   * Implemented active-session lookup, filtering out revoked and expired sessions.
   * Converted `sql.ErrNoRows` into the domain-level `ErrSessionNotFound`.
   * Implemented session revocation by setting `revoked_at` only for sessions that have not already been revoked.
   * Added contextual wrapping for database operation failures.

6. **internal/auth/transport/identity.go**

   * Added the `AuthenticatedUser` transport identity containing the authenticated user's UUID.
   * Added a private context key type for authenticated identities.
   * Added a helper to attach the authenticated user to the request context for downstream handlers.

7. **internal/auth/transport/session_cookie.go**

   * Added session-cookie creation using the `golist_session` cookie name.
   * Configured session cookies with:

     * application-wide path;
     * expiration and maximum age;
     * `HttpOnly`;
     * configurable `Secure`;
     * strict same-site behavior.
   * Added cookie clearing with an expired value and negative maximum age.
   * Preserved the security-related cookie attributes when clearing an existing session.

8. **internal/auth/transport/session_middleware.go**

   * Added the `SessionValidator` interface for middleware-level session validation.
   * Added `SessionAuth` middleware to authenticate requests through the `golist_session` cookie.
   * Rejected requests when the cookie is absent, empty, expired, revoked, or otherwise not associated with an active session.
   * Added the authenticated user identity to the request context before invoking protected handlers.
   * Added standardized unauthorized responses using the shared HTTP error format and request identifier.
   * Added internal-error logging with the request identifier for unexpected validation failures.
   * Added standardized internal-server-error responses without exposing implementation details to clients.

### Conclusion

This change establishes the core session authentication architecture for GoList, separating authentication orchestration, domain contracts, SQL persistence, and HTTP concerns.

Session tokens are generated securely, stored only as hashes, validated against expiration and revocation state, and transported through protected HTTP-only cookies. Authenticated requests now carry a user identity in their context for use by protected application handlers.


## 2026/07/20 - vol-02/cap11b

This change introduces the initial authentication flow for GoList users and prepares the persistence layer for session management.

The user application service can now validate credentials while preventing user enumeration through a single public authentication error. The update also expands automated coverage for the application and HTTP transport layers and adds the database structure required to store revocable sessions.

1. **internal/users/application/service.go**

   * Added the `ErrInvalidCredentials` application error for failed authentication attempts.
   * Added the `Authenticate` method to the user service.
   * Normalized login email addresses by trimming whitespace and converting them to lowercase before repository lookup.
   * Retrieved users through the existing `FindByEmail` repository operation.
   * Converted missing-user and password-comparison failures into the same `ErrInvalidCredentials` result.
   * Preserved unexpected repository failures so infrastructure errors can be handled separately.
   * Returned the authenticated domain user after successful credential validation.

2. **internal/users/application/service_test.go**

   * Added service-level tests for successful authentication.
   * Verified email normalization before repository access.
   * Verified that the stored password hash and submitted password are forwarded to the password hasher.
   * Added coverage for incorrect passwords and missing users.
   * Confirmed that password comparison is not attempted when the user does not exist.
   * Added coverage ensuring unexpected repository errors are preserved.
   * Extended the user repository stub to support `FindByEmail` inputs, results, and failures.
   * Extended the password hasher stub to record comparison calls and simulate comparison errors.

3. **internal/users/transport/http.go**

   * Added the `LoginRequest` DTO containing the email and password fields required by the authentication endpoint.

4. **internal/users/transport/http_test.go**

   * Added HTTP transport tests for user registration.
   * Verified that successful registration returns HTTP `201 Created`.
   * Verified the JSON content type and standardized `data` response envelope.
   * Confirmed that registration responses contain only the user ID, name, and email.
   * Ensured that plaintext passwords and password hashes are never exposed in HTTP responses.
   * Added coverage for converting duplicate-email conflicts into HTTP `409 Conflict`.
   * Added coverage for converting unexpected service failures into HTTP `500 Internal Server Error`.
   * Verified the standardized error codes and public error messages returned by the shared HTTP handler.
   * Added transport-specific repository and password hasher stubs.

5. **migrations/000005_create_sessions.up.sql**

   * Added the `sessions` table for storing authenticated user sessions.
   * Used a hashed token as the session primary key.
   * Associated each session with a user through a foreign key using cascading deletion.
   * Added creation, expiration, and optional revocation timestamps.
   * Added a constraint requiring session expiration to occur after creation.
   * Added indexes for user-based session lookup and expiration-based queries.

6. **migrations/000005_create_sessions.down.sql**

   * Added the rollback migration for removing the `sessions` table.

### Conclusion

The user module now supports credential verification with normalized email lookup, secure password comparison, and a consistent invalid-credentials response.

The added tests strengthen application and transport behavior, while the new sessions migration establishes the database foundation for issuing, expiring, revoking, and managing authenticated sessions.


## 2026/07/20 - vol-02/cap11a

This change set implements the initial user registration flow across the domain, application, infrastructure, and HTTP transport layers.

The registration endpoint now validates and normalizes user input, securely hashes passwords with bcrypt, persists password hashes in PostgreSQL, maps application errors to the existing HTTP error handling structure, and returns a standardized JSON response.

1. **Makefile**

   * Added the `colima-start` target to initialize Colima for Docker-based development on macOS.
   * Added a validation step that reports an error when Colima is not installed.

2. **cmd/main.go**

   * Added the dependency composition required by the user registration flow.
   * Instantiated the SQL user repository.
   * Configured the bcrypt password hasher with the default bcrypt cost.
   * Created the user application service and HTTP handler.
   * Injected the user handler into the middleware and route initialization flow.

3. **cmd/server.go**

   * Updated `newMiddleware` to receive the user HTTP handler.
   * Forwarded the handler to the public route registration function.
   * Preserved the existing common and authenticated middleware chains.

4. **cmd/register_routes.go**

   * Updated public route registration to accept the user transport handler.
   * Connected `POST /users` to the new `Handler.Register` method.
   * Replaced the previous placeholder user creation handler with the application-backed registration flow.

5. **cmd/users.go**

   * Disabled the temporary `createUser` placeholder handler.
   * Kept the remaining user CRUD placeholder handlers unchanged for later implementation.

6. **cmd/handlers_test.go**

   * Removed the deprecated `createUser` placeholder from response and write-failure test cases.
   * Preserved coverage for the remaining placeholder handlers.

7. **cmd/main_test.go**

   * Updated middleware tests to satisfy the new user handler dependency.
   * Passed a nil handler where user registration is not exercised by the tests.

8. **internal/users/application**

   * Added the user registration application service.
   * Introduced `RegisterInput` as the application-level registration input model.
   * Normalized names by trimming surrounding whitespace.
   * Normalized emails by trimming whitespace and converting them to lowercase.
   * Added validation for required names, required and correctly formatted emails, and passwords between 8 and 72 characters.
   * Prevented password hashing and repository access when validation fails.
   * Added password hashing before user persistence.
   * Converted duplicate-email domain errors into application conflict errors.
   * Preserved underlying password hasher and repository errors for centralized handling.
   * Added unit tests covering successful registration, input normalization, validation failures, hashing errors, duplicate emails, repository errors, and password length limits.
   * Added repository and password hasher stubs to isolate the application service during testing.

9. **internal/users/domain**

   * Added the `PasswordHasher` interface with password hashing and comparison operations.
   * Added `CreateUseDTO` to group the information required when creating a user.
   * Extended the user entity with the `PasswordHash` field.
   * Updated the user repository contract to receive the creation DTO instead of independent name and email arguments.
   * Reformatted repository method signatures for improved readability.

10. **internal/users/infrastructure/bcrypt_hasher.go**

    * Added a bcrypt implementation of the domain password hasher contract.
    * Added configurable bcrypt cost support.
    * Wrapped password generation failures with contextual error information.
    * Added password comparison using bcrypt's hash verification operation.
    * Added tests for successful hashing and comparison, incorrect passwords, and invalid bcrypt costs.

11. **internal/users/infrastructure/sql_repository.go**

    * Updated user creation to receive `CreateUseDTO`.
    * Included the password hash when constructing and inserting users.
    * Updated the user insert statement to persist `password_hash`.
    * Updated lookup queries to retrieve password hashes.
    * Used `COALESCE` when reading password hashes to support records where the new column is still null.
    * Populated the password hash field in users returned by ID and email lookups.

12. **internal/users/infrastructure/sql_repository_test.go**

    * Updated SQL expectations to include the `password_hash` column and argument.
    * Updated repository creation tests to use `CreateUseDTO`.
    * Added assertions for password hash persistence and retrieval.
    * Added mock row helpers containing the password hash column.
    * Preserved coverage for successful operations and database failures.

13. **internal/users/transport/http.go**

    * Added the HTTP transport layer for user registration.
    * Added `RegisterRequest` for decoding name, email, and password from JSON.
    * Added `UserResponse` to expose only the registered user's identifier, name, and email.
    * Added a user handler backed by the application service.
    * Converted malformed JSON bodies into bad-request application errors.
    * Forwarded validated registration data to the application service.
    * Returned successful registrations with HTTP `201 Created`.
    * Prevented password hashes from being included in the HTTP response.

14. **internal/shared/http/response/response.go**

    * Added `DataResponse` as the standard envelope for successful response payloads.
    * Added `WriteData` to serialize data responses, set the JSON content type, write the supplied status code, and send the encoded body.
    * Added contextual errors for JSON serialization failures.
    * Standardized response-writing log messages in English.

15. **internal/shared/http/handler/handler.go**

    * Reformatted the `AppHandler` function type declaration for readability.
    * Preserved the centralized conversion of application errors into HTTP responses.

16. **internal/shared/errors/error_test.go**

    * Replaced direct structural comparison of application errors with focused assertions.
    * Added independent checks for error codes and messages.
    * Added error-chain verification to ensure constructors preserve wrapped causes.
    * Improved compatibility with error types containing wrapped error values.

17. **internal/integration/sql_repositories_test.go**

    * Updated the integration repository flow to create users through `CreateUseDTO`.
    * Added a password hash to the integration test user data.
    * Adapted the test to the updated user repository contract.

18. **migrations/000004_add_password_hash_to_users**

    * Added the `password_hash` column to the `users` table.
    * Allowed null values to preserve compatibility with existing user records.
    * Added a check constraint preventing non-null password hashes from being blank.
    * Added the corresponding down migration to remove the column.

19. **go.mod and go.sum**

    * Added `golang.org/x/crypto` as a direct dependency for bcrypt password handling.
    * Updated the indirect `golang.org/x/sync` and `golang.org/x/text` dependencies.
    * Regenerated dependency checksums.

### Conclusion

The API now provides an application-backed `POST /users` registration endpoint with input validation, email normalization, secure bcrypt password hashing, database persistence, and standardized JSON responses.

The implementation establishes clear boundaries between HTTP transport, application logic, domain contracts, and infrastructure while adding focused unit, repository, and integration coverage for the registration workflow.


## 2026/07/18 - vol-02/cap10e

This update introduces the initial item persistence layer, expands list membership support, and adds comprehensive automated testing for the SQL repositories and HTTP infrastructure.

The change also establishes a GitHub Actions continuous integration workflow backed by PostgreSQL 17, ensuring that formatting, static analysis, unit tests, and database integration tests are verified on every push and pull request.

### Continuous integration

1. **`.github/workflows/ci.yml`**

   * Added a GitHub Actions workflow triggered by pushes and pull requests.
   * Configured a PostgreSQL 17 Alpine service with dedicated test credentials and health checks.
   * Exposed the test database through the `GOLIST_TEST_DATABASE_URL` environment variable.
   * Configured the workflow to use the Go version declared in `go.mod`.
   * Enabled Go module caching through `actions/setup-go`.
   * Added validation steps for:

     * source formatting with `gofmt`;
     * static analysis with `go vet`;
     * unit and PostgreSQL integration tests with `go test ./... -count=1`.
   * Restricted workflow permissions to read-only repository contents.
   * Added a ten-minute timeout to prevent stalled CI executions.

### Item domain and persistence

2. **`internal/items/domain/errors.go`**

   * Added the `ErrItemNotFound` domain error.
   * Established a domain-level error that repository implementations can return when an item does not exist.

3. **`internal/items/domain/item.go`**

   * Added the `ShoppingItem` domain entity.
   * Defined UUID identifiers for the item and its parent shopping list.
   * Added description, quantity, status, creation timestamp, and update timestamp fields.
   * Added the `ItemStatus` type.
   * Defined the supported `pending` and `purchased` item states.

4. **`internal/items/domain/repository.go`**

   * Added the `ItemRepository` contract.
   * Defined repository operations for:

     * creating an item;
     * listing items belonging to a shopping list;
     * updating item data and status;
     * deleting an item.
   * Used `context.Context` and UUID identifiers throughout the persistence interface.

5. **`internal/items/infrastructure/sql_repository.go`**

   * Added the PostgreSQL-backed `SQLItemRepository`.
   * Added a constructor receiving the shared `*sql.DB` connection.
   * Added a compile-time assertion that the SQL repository implements `domain.ItemRepository`.
   * Implemented item creation with:

     * generated UUIDs;
     * default quantity of one;
     * default `pending` status;
     * database-provided status and timestamps.
   * Implemented ordered item listing by shopping list.
   * Added row scanning and iteration error handling for list queries.
   * Implemented item updates for description, quantity, status, and `updated_at`.
   * Implemented item deletion with affected-row verification.
   * Mapped `sql.ErrNoRows` to `domain.ErrItemNotFound`.
   * Added contextual wrapping to database errors while preserving their original causes.

6. **`internal/items/infrastructure/sql_repository_test.go`**

   * Added SQL mock tests for all item repository operations.
   * Verified successful item creation, generated identifiers, default values, and returned timestamps.
   * Verified item listing order and empty result behavior.
   * Covered query, row scan, and row iteration failures.
   * Verified successful item updates and returned persisted values.
   * Verified missing-item translation during updates.
   * Covered successful deletion, missing items, execution failures, and affected-row inspection failures.
   * Added direct tests for item error translation.
   * Added reusable SQL query constants, mock repository setup, row builders, and wrapped-error assertions.

### List memberships and domain timestamps

7. **`internal/lists/domain/errors.go`**

   * Added the `ErrMembershipNotFound` domain error.
   * Preserved the existing `ErrListNotFound` error.

8. **`internal/lists/domain/list.go`**

   * Replaced integer list timestamps with `time.Time`.
   * Removed JSON serialization tags from the domain entity.
   * Kept the list domain model focused on persistence-independent business data.

9. **`internal/lists/domain/membership.go`**

   * Added the `Membership` domain entity.
   * Added identifiers for the membership, shopping list, and user.
   * Added the membership creation timestamp.
   * Added the `MembershipRole` type.
   * Defined the supported `owner`, `editor`, and `viewer` roles.

10. **`internal/lists/domain/repository.go`**

    * Added the `MembershipRepository` contract.
    * Added membership lookup by shopping-list ID and user ID.

11. **`internal/lists/infrastructure/sql_repository.go`**

    * Expanded list lookup error handling with contextual information containing the list identifier.
    * Added the PostgreSQL-backed `SQLMembershipRepository`.
    * Added a constructor receiving the shared database connection.
    * Added a compile-time assertion that the implementation satisfies `domain.MembershipRepository`.
    * Implemented membership lookup by list and user.
    * Added scanning for membership identifiers, role, and creation timestamp.
    * Translated `sql.ErrNoRows` into `domain.ErrMembershipNotFound`.
    * Wrapped lookup and scan failures with the affected list and user identifiers.

12. **`internal/lists/infrastructure/sql_repository_test.go`**

    * Updated list repository tests to use `time.Time` timestamps instead of Unix integer values.
    * Updated list creation and lookup assertions to compare timestamp values with `Time.Equal`.
    * Added membership repository tests covering:

      * successful membership retrieval;
      * owner-role mapping;
      * missing-membership domain errors;
      * wrapped database access failures;
      * wrapped row scanning failures.
    * Verified that unexpected database errors are not incorrectly translated into missing-membership errors.

### PostgreSQL integration coverage

13. **`internal/integration/sql_repositories_test.go`**

    * Added end-to-end integration tests for the user, list, membership, and item SQL repositories.
    * Added a complete persistence flow covering:

      * user creation;
      * shopping-list creation;
      * automatic owner-membership creation;
      * owner-role lookup;
      * item creation and listing;
      * item status updates;
      * item deletion;
      * not-found behavior across repositories.
    * Added a transaction rollback test ensuring that a shopping list is not persisted when owner-membership creation fails.
    * Added PostgreSQL constraint tests for:

      * blank user names;
      * blank user emails;
      * duplicate user emails;
      * blank shopping-list names;
      * missing membership references;
      * invalid membership roles;
      * duplicate memberships;
      * multiple owners for the same list;
      * missing item list references;
      * blank item descriptions;
      * non-positive item quantities;
      * invalid item statuses.
    * Verified PostgreSQL error codes and constraint names through `pgconn.PgError`.
    * Added a cascade deletion test confirming that removing a shopping list deletes its memberships and items while preserving its users.
    * Added isolated test schemas generated for each test execution.
    * Restricted each integration-test database handle to a single connection so the configured `search_path` remains consistent.
    * Added automatic migration discovery and ordered application of all `*.up.sql` files.
    * Added cleanup routines to remove isolated schemas and close database connections.
    * Configured integration tests to skip when `GOLIST_TEST_DATABASE_URL` is not available.
    * Added reusable helpers for fixtures, domain-error checks, PostgreSQL constraint assertions, and row-count validation.

### HTTP and middleware test coverage

14. **`cmd/handlers_test.go`**

    * Added table-driven tests for all current user, list, and item placeholder handlers.
    * Verified that each handler writes its expected response body without returning an error.
    * Added a custom failing `http.ResponseWriter`.
    * Covered response-write failures that simulate disconnected clients.
    * Verified the current handler behavior of logging or absorbing write failures while returning `nil`.

15. **`internal/shared/http/response/response_test.go`**

    * Added a failing response writer for JSON error-response tests.
    * Added coverage for failures occurring while writing an HTTP error response.
    * Verified that the expected status code and `application/json` content type are still configured before the write failure occurs.

16. **`internal/shared/middleware/request_id.go`**

    * Introduced the replaceable `readRandom` function variable.
    * Preserved `crypto/rand.Read` as the production implementation.
    * Made request-ID generation failures deterministic and testable without changing runtime behavior.

17. **`internal/shared/middleware/request_id_test.go`**

    * Added coverage for failures from the cryptographic random source.
    * Verified that failed request-ID generation returns an empty identifier and preserves the original error.
    * Added middleware-level coverage for request-ID generation failures.
    * Verified that the next handler is not called after generation failure.
    * Verified that the middleware returns an internal-server-error response without an `X-Request-ID` header.
    * Verified that the failure response uses the JSON content type.
    * Restored the original random source after each test to avoid cross-test state contamination.

### User domain cleanup

18. **`internal/users/domain/user.go`**

    * Removed JSON serialization tags from the `User` domain entity.
    * Kept transport serialization concerns separate from the core user model.
    * Preserved UUID identifiers and `time.Time` creation and update timestamps.

### Conclusion

This change establishes the item domain and its PostgreSQL repository, introduces list membership retrieval, and aligns persisted domain timestamps with Go’s `time.Time` type.

The project now has broader unit and integration coverage for repositories, database constraints, transaction rollback, cascade behavior, handlers, response failures, and middleware error paths.

A PostgreSQL-backed CI pipeline now validates formatting, static analysis, and the complete automated test suite on every push and pull request.


## 2026/07/18 - vol-02/cap10d

This commit consolidates the repository abstraction for the shopping list domain by introducing the `ListRepository` interface and refactoring the SQL implementation to follow it. The infrastructure layer now exposes an explicit SQL repository, improving the separation between the domain and persistence concerns.

In addition, support for retrieving shopping lists by identifier was implemented, including proper translation of persistence errors into domain errors. The test suite was expanded to validate successful retrieval, missing resources, and unexpected database failures.

### 1. Introduced the repository contract

The shopping list domain now defines the `ListRepository` interface, exposing the operations required by the application independently of the persistence mechanism.

**Highlights**

* Added `ListRepository` interface.
* Declared `Create()` operation.
* Declared `FindByID()` operation.
* Improved separation between the domain and infrastructure layers.

### 2. Added domain-specific errors

A dedicated domain error was introduced to represent missing shopping lists without exposing database implementation details.

**Highlights**

* Added `ErrListNotFound`.
* Standardized the domain representation of missing resources.

### 3. Refactored the SQL repository

The previous `ListStore` implementation was renamed and adapted to explicitly represent a SQL-backed repository.

**Highlights**

* Renamed `ListStore` to `SQLListRepository`.
* Added `NewSQLListRepository()` constructor.
* Added compile-time interface assertion.
* Improved naming consistency with the repository abstraction.

### 4. Implemented list retrieval by identifier

The SQL repository now supports loading shopping lists directly from the database by their identifier.

**Highlights**

* Implemented `FindByID()`.
* Added SQL query for loading shopping lists.
* Returned populated `ShoppingList` entities.

### 5. Added persistence error translation

Database-specific errors are now converted into domain-level errors before being returned to callers.

**Highlights**

* Added `translateListError()`.
* Mapped `sql.ErrNoRows` to `domain.ErrListNotFound`.
* Wrapped unexpected database failures with contextual information.

### 6. Expanded repository tests

The repository test suite was updated to cover the new functionality and the repository refactoring.

**Highlights**

* Renamed repository tests to match the new implementation.
* Updated all existing tests to use `SQLListRepository`.
* Added successful `FindByID()` test.
* Added missing-list test validating `ErrListNotFound`.
* Added unexpected database error test validating wrapped errors.

### Conclusion

This commit establishes a clean repository abstraction for shopping lists, aligns the SQL implementation with the domain contract, introduces consistent domain error handling, and expands test coverage for retrieval operations and persistence error translation.


## 2026/07/17 - vol-02/cap10c

This change introduces a domain-oriented repository contract for users and refactors the SQL persistence implementation to conform to it.

It also adds standardized domain errors, email-based user lookup, database error translation, and expanded repository tests to verify the new behavior.

1. **internal/users/domain/errors.go**

   * Added `ErrUserNotFound` as the domain-level error for operations involving nonexistent users.
   * Added `ErrEmailAlreadyExists` to represent attempts to persist duplicate user email addresses.
   * Centralized user-related errors in the domain package so application layers do not depend directly on database-specific errors.

2. **internal/users/domain/repository.go**

   * Added the `UserRepository` interface to define the persistence contract required by the users domain.
   * Defined operations for creating users and retrieving them by ID or email.
   * Used `context.Context` in repository operations to support request cancellation, deadlines, and database context propagation.

3. **internal/users/infrastructure/sql_repository.go**

   * Renamed `store.go` to `sql_repository.go` to explicitly identify the SQL-based repository implementation.
   * Renamed `UserStore` to `SQLUserRepository`.
   * Renamed the constructor from `NewUserStore` to `NewSQLUserRepository`.
   * Added a compile-time assertion confirming that `SQLUserRepository` implements `domain.UserRepository`.
   * Added `FindByEmail` to retrieve users through their email address.
   * Updated user creation, lookup, listing, update, and deletion operations to translate infrastructure errors into domain errors.
   * Added translation of `sql.ErrNoRows` into `domain.ErrUserNotFound`.
   * Added translation of PostgreSQL unique-constraint violations on `users_email_unique` into `domain.ErrEmailAlreadyExists`.
   * Preserved unexpected database errors as wrapped causes while adding repository access context.
   * Updated deletion behavior to return `domain.ErrUserNotFound` when no user row is affected.

4. **internal/users/infrastructure/sql_repository_test.go**

   * Renamed `store_test.go` to align the test file with the new SQL repository naming.
   * Updated the mock repository helper to construct `SQLUserRepository`.
   * Updated missing-user assertions to expect `domain.ErrUserNotFound` instead of `sql.ErrNoRows`.
   * Added tests for successful user lookup by email.
   * Added tests for missing users and database failures during email lookup.
   * Added tests for translating missing rows into `ErrUserNotFound`.
   * Added tests for translating duplicate email constraint violations into `ErrEmailAlreadyExists`.
   * Added coverage confirming that unexpected database errors remain available through error wrapping.

### Conclusion

The users module now exposes a domain-level repository abstraction while keeping SQL-specific behavior isolated in the infrastructure layer.

Repository operations provide consistent domain errors for missing users and duplicate emails, enabling upper layers to handle persistence failures without depending on SQL or PostgreSQL implementation details.


## 2026/07/17 - vol-02/cap10b

This change set introduces the initial persistence layer for shopping lists, memberships, and shopping items. It adds the database schema required to represent shared lists, their members, ownership rules, and associated items.

The list domain model and transactional creation workflow were also implemented, ensuring that a new list and its owner membership are persisted atomically. Automated tests cover the successful operation and the main database failure scenarios.

1. **Makefile**

   * Added the `MIGRATION_NAME` variable for explicitly naming new database migrations.
   * Updated the `migrate-create` target to prefer `MIGRATION_NAME` while retaining `NAME` for backward compatibility.
   * Improved the validation message with the new recommended migration creation syntax.
   * Added the `migration-create` alias for the existing `migrate-create` target.

2. **internal/lists/domain/list.go**

   * Added the `ShoppingList` domain model.
   * Defined UUID-based identification, list naming, and creation and update timestamp fields.
   * Added JSON field mappings for API serialization.

3. **internal/lists/infrastructure/store.go**

   * Added `ListStore` as the database persistence component for shopping lists.
   * Implemented transactional list creation through the `Create` method.
   * Generated a UUID for each new shopping list.
   * Inserted the list into the `shopping_lists` table and retrieved its creation and update timestamps.
   * Added the creator to the `memberships` table with the `owner` role.
   * Ensured that list and owner creation are committed atomically.
   * Added contextual error wrapping for transaction initialization, list insertion, owner insertion, and transaction commit failures.
   * Added automatic rollback for incomplete transactions.

4. **internal/lists/infrastructure/store_test.go**

   * Added SQL mock-based tests for `ListStore.Create`.
   * Verified successful transactional creation of a shopping list and its owner membership.
   * Validated the generated list identifier, name, and returned timestamps.
   * Added coverage for failures when:

     * starting the transaction;
     * inserting the shopping list;
     * inserting the owner membership;
     * committing the transaction.
   * Verified that database errors are returned with their corresponding operation context.
   * Verified rollback behavior for failures occurring before the commit.

5. **migrations/000002_create_lists_items_and_memberships.up.sql**

   * Added the `shopping_lists` table with UUID identification, name, and timestamp fields.
   * Added a constraint preventing blank list names.
   * Added the `memberships` table to associate users with shopping lists.
   * Defined the supported membership roles as `owner`, `editor`, and `viewer`.
   * Added foreign keys connecting memberships to shopping lists and users.
   * Configured list deletion to cascade to its memberships.
   * Added a uniqueness constraint preventing duplicate memberships for the same user and list.
   * Added a partial unique index ensuring that each shopping list has only one owner.
   * Added an index for membership queries by user.

6. **migrations/000002_create_lists_items_and_memberships.down.sql**

   * Added rollback operations for the memberships and shopping lists schema.
   * Ensured that memberships are removed before their referenced shopping lists.

7. **migrations/000003_create_shopping_items.up.sql**

   * Added the `shopping_items` table for storing items associated with shopping lists.
   * Defined item description, quantity, status, and timestamp fields.
   * Added a foreign key to `shopping_lists` with cascading deletion.
   * Added constraints preventing blank descriptions and non-positive quantities.
   * Restricted item status values to `pending` and `purchased`.
   * Added an index for retrieving items by shopping list.

8. **migrations/000003_create_shopping_items.down.sql**

   * Added the rollback operation for the `shopping_items` table.

### Conclusion

The GoList persistence model now supports shopping lists, list memberships, ownership rules, and shopping items with database-level integrity constraints.

Shopping-list creation is performed transactionally, ensuring that a list cannot be persisted without its corresponding owner membership. The accompanying tests validate both the expected workflow and the principal database failure paths.


## 2026/07/17 - vol-2/cap10

This change introduces the first PostgreSQL persistence layer for GoList, covering database configuration, connection initialization, schema migration, and user storage operations.

The application now validates connection-pool settings, establishes and verifies the database connection during startup, and provides a tested SQL-backed store for user CRUD operations.

### Database configuration and initialization

1. **Environment configuration examples**

   * Added database connection-pool settings to the development, staging, and production environment examples.
   * Defined configurable limits for maximum open and idle connections.
   * Added connection maximum idle time and lifetime settings.
   * Preserved environment-specific PostgreSQL credentials and restart policies.

2. **internal/bootstrap/config.go**

   * Extracted the application configuration types and validation logic from `bootstrap.go`.
   * Added `DBConfig` to represent the database URL and connection-pool settings.
   * Extended `Config` with the database configuration.
   * Added validation for:

     * required database URL;
     * positive maximum open connections;
     * non-negative maximum idle connections;
     * maximum idle connections not exceeding maximum open connections;
     * positive connection idle time;
     * positive connection lifetime.
   * Preserved validation of the server port, environment, read timeout, and allowed CORS origin.
   * Kept the `Addr` helper for generating the HTTP server address.

3. **internal/bootstrap/bootstrap.go**

   * Extended `LoadConfig` to read the database URL and connection-pool settings from environment variables.
   * Added default values for optional pool settings:

     * 10 maximum open connections;
     * 5 maximum idle connections;
     * 300 seconds maximum idle time;
     * 1,800 seconds maximum connection lifetime.
   * Converted the duration settings from seconds into `time.Duration` values.
   * Included the resulting `DBConfig` in the application configuration.
   * Delegated application and database validation to the configuration types defined in `config.go`.

4. **internal/bootstrap/bootstrap_test.go**

   * Updated the environment-variable cleanup helpers to include all database settings.
   * Added tests for invalid numeric database configuration values.
   * Added coverage for rejecting idle-connection limits greater than the open-connection limit.
   * Updated configuration-loading tests to provide the required database URL.
   * Verified the default database pool limits and connection durations.
   * Added coverage for the default local allowed origin in the test environment.
   * Moved configuration validation and address tests to the dedicated configuration test file.

5. **internal/bootstrap/config_test.go**

   * Added isolated tests for application configuration validation.
   * Added table-driven tests for every `DBConfig` validation rule.
   * Preserved tests for valid and invalid ports, environments, timeouts, and allowed origins.
   * Added tests for the `Config.Addr` helper after its extraction from `bootstrap.go`.

6. **cmd/database.go**

   * Added database initialization using `database/sql` with the pgx standard-library driver.
   * Configured maximum open connections, maximum idle connections, idle timeout, and connection lifetime.
   * Added a five-second timeout for the initial database health check.
   * Verified connectivity through `PingContext` before returning the connection.
   * Closed the database handle when the connectivity check fails.
   * Wrapped connection-opening and ping failures with operation-specific context.
   * Exposed replaceable database-opening and timeout variables to support isolated tests.

7. **cmd/database_test.go**

   * Added tests for database driver initialization failures.
   * Verified that connection-opening errors are wrapped and returned without a database handle.
   * Verified that failed health checks close the database connection.
   * Added a successful initialization test using `sqlmock`.
   * Confirmed that the configured maximum number of open connections is applied.
   * Restored injectable database variables after the test suite completes.

8. **cmd/main.go**

   * Initialized the PostgreSQL connection after loading and validating the application configuration.
   * Added fatal startup handling when the database cannot be opened or reached.
   * Deferred database closure for orderly resource cleanup when the application terminates.
   * Ensured that the HTTP server starts only after database connectivity has been verified.

### User persistence

9. **internal/users/domain/user.go**

   * Added the initial user domain model.
   * Defined UUID identification, name, email, creation time, and update time fields.
   * Added JSON field names for future API serialization.

10. **internal/users/infrastructure/store.go**

* Added `UserStore` backed by `database/sql`.
* Added a constructor receiving the shared database connection.
* Implemented user creation with generated UUIDs and returned database timestamps.
* Implemented user lookup by UUID.
* Implemented ordered user listing.
* Implemented user updates with automatic `updated_at` refresh.
* Implemented user deletion with affected-row validation.
* Added contextual error wrapping for inserts, queries, scans, row iteration, updates, and deletions.
* Added explicit handling for missing users returned as `sql.ErrNoRows`.

11. **internal/users/infrastructure/store_test.go**

* Added SQL-mocked tests for all user store operations.
* Verified successful user creation, generated UUIDs, and returned timestamps.
* Covered create, lookup, list, update, and delete database failures.
* Added missing-user scenarios for lookup, update, and deletion.
* Verified empty user-list behavior.
* Added coverage for row scanning and iteration errors.
* Verified affected-row handling during deletion.
* Added shared test helpers for mock store creation, user result rows, and wrapped-error assertions.

### Database schema and tooling

12. **migrations/000001_create_users.up.sql**

* Added the initial `users` table migration.
* Defined UUID primary keys and required name and email fields.
* Added creation and update timestamps with database-generated defaults.
* Added constraints preventing blank names and email addresses.
* Added a unique constraint for user email addresses.

13. **migrations/000001_create_users.down.sql**

* Added the rollback migration for removing the `users` table.
* Used conditional table removal to make rollback tolerant of an already-absent table.

14. **Makefile**

* Added `migrate` as an alias for applying pending migrations.
* Included the new target in the phony target declaration.
* Documented environment selection through the target usage message.

15. **go.mod and go.sum**

* Added pgx as the PostgreSQL driver used through `database/sql`.
* Added `go-sqlmock` for isolated database and repository tests.
* Added Google UUID support for user identifiers.
* Registered the transitive dependencies required by the new database packages.

### Conclusion

GoList now has the foundational database infrastructure required for persistent application data. Configuration, validation, connection management, startup verification, and migration support are integrated into the application bootstrap process.

The user module now includes its initial domain entity and a fully tested PostgreSQL store supporting CRUD operations with contextual error handling. This establishes the base for connecting the HTTP layer to persistent user data in subsequent changes.


## 2026/07/17 - vol-2/cap09-tests

This change introduces environment-aware application configuration and restructures the GoList startup process around a dedicated bootstrap module. The server can now be initialized for development, staging, or production using explicit command-line flags and environment files.

The update also makes HTTP server parameters and CORS behavior configurable, expands the project Makefile with environment-specific execution targets, and adds comprehensive tests for configuration loading, option parsing, middleware composition, and server creation.

### Environment configuration

1. **.env.dev.example**

   * Added the development environment configuration template.
   * Defined the development profile, server port, local allowed origin, read timeout, and enabled debug mode.

2. **.env.stag.example**

   * Added the staging environment configuration template.
   * Defined the staging profile, server port, staging allowed origin, read timeout, and disabled debug mode.

3. **.env.prod.example**

   * Added the production environment configuration template.
   * Defined the production profile, server port, production allowed origin, read timeout, and disabled debug mode.

4. **.gitignore**

   * Added rules to exclude local `.env` files from version control.
   * Preserved generic and environment-specific example files so configuration templates remain tracked.

### Application bootstrap

5. **internal/bootstrap/bootstrap.go**

   * Added the `Config` type to centralize the application environment, port, allowed origin, read timeout, and debug state.
   * Added constants for development, staging, production, and test environments.
   * Added `Config.Addr` to derive the HTTP server address from the configured port.
   * Implemented configuration loading through environment-specific files using `godotenv`.
   * Added validation to ensure the selected command-line environment matches `APP_ENV`.
   * Added default values for the server port, read timeout, development origin, and debug behavior.
   * Added parsing helpers for string, integer, boolean, and duration environment values.
   * Added validation for environment names, port ranges, positive read timeouts, required origins, and invalid local origins in staging or production.

6. **internal/bootstrap/options.go**

   * Added the `Options` type for startup configuration.
   * Implemented command-line parsing for `-dev`, `-stag`, `-prod`, and `-debug`.
   * Mapped each environment flag to its corresponding `.env` file.
   * Added validation requiring exactly one environment profile.
   * Added errors for missing environments, conflicting environment flags, and unsupported flags.

7. **go.mod and go.sum**

   * Added `github.com/joho/godotenv` as a project dependency.
   * Added dependency checksums for reproducible module resolution.

### Server initialization and middleware

8. **cmd/main.go**

   * Refactored server construction into the testable `newServer` function.
   * Configured the HTTP server address and read timeout from `bootstrap.Config`.
   * Extracted middleware and route composition into the `newMiddleware` function.
   * Updated CORS initialization to receive the allowed origin from the active environment configuration.
   * Added command-line option parsing before application startup.
   * Added environment file loading and configuration validation.
   * Added startup logging for debug mode, server address, and active environment.
   * Replaced the direct `http.ListenAndServe` call with a configured `http.Server`.
   * Added fatal logging for invalid flags, invalid configuration, and server termination errors.

9. **internal/shared/middleware/cors.go**

   * Refactored `CORS` into a configurable middleware factory.
   * Removed the package-level allowed-origin map and origin validation helper.
   * Added support for injecting a single environment-specific allowed origin.
   * Preserved preflight handling and the configured allowed methods and headers.
   * Continued emitting `Access-Control-Allow-Origin` and `Vary: Origin` only when the request origin matches the configured value.

### Tests

10. **cmd/main_test.go**

* Added tests for HTTP server construction.
* Verified the configured address, handler, and read timeout.
* Added integration-style tests for the common middleware chain.
* Verified CORS preflight responses and request ID propagation.
* Added coverage for authenticated route protection and the `WWW-Authenticate` response header.

11. **internal/bootstrap/bootstrap_test.go**

* Added table-driven tests for configuration validation.
* Covered valid configurations, empty and invalid ports, unsupported environments, invalid read timeouts, missing origins, and local origins in production.
* Added tests for address construction.
* Added coverage for string, integer, boolean, and duration environment parsing behavior.
* Added tests for configuration loading from temporary environment files.
* Verified default values for optional development settings.
* Added coverage for missing files, invalid configuration values, debug overrides, and production origin requirements.
* Added environment cleanup helpers to prevent process-level environment variables from leaking between tests.

12. **internal/bootstrap/options_test.go**

* Added tests for development environment selection.
* Verified debug flag handling.
* Added coverage for unknown flags, missing environment selection, and conflicting environment flags.

### Development workflow

13. **Makefile**

* Changed the default target to `help`.
* Updated the application command path from `./cmd/golist` to `./cmd`.
* Expanded the help output with descriptions of commonly overridden variables.
* Reorganized targets into dependency, quality, build, database, and Git workflow groups.
* Added `dev`, `stag`, and `prod` targets for environment-specific application execution.
* Updated the development target to enable debug mode explicitly.
* Improved descriptions and error messages across linting, testing, migration, build, Git, and GitHub CLI targets.
* Made `golangci-lint` absence fail explicitly instead of continuing silently.
* Preserved configurable module, migration, branch, pull request, commit message, and diff file variables.
* Updated Git history output to run silently through the Makefile command wrapper.

14. **bin/golist**

* Added the generated GoList executable binary under the configured build output directory.

### Conclusion

This change establishes a validated, environment-specific bootstrap process for GoList and removes hard-coded server and CORS configuration from the application startup path.

The application can now be executed consistently across development, staging, and production profiles, with automated tests covering the main configuration, server, and middleware behaviors. The expanded Makefile also provides a clearer and more complete local development workflow.


## 2026/07/14 - vol2-cap09-s06

This change introduces environment-based application configuration for development, staging, and production profiles. It adds command-line environment selection, `.env` file loading, configuration parsing, validation, and server initialization based on the selected runtime profile.

The update also refactors the HTTP startup flow, makes the CORS middleware configurable, expands automated coverage for bootstrap and server behavior, and reorganizes the Makefile to support environment-specific execution and clearer project workflows.

1. **Environment configuration files**

   * Added `.env.dev.example`, `.env.stag.example`, and `.env.prod.example`.
   * Defined example values for the application environment, HTTP port, allowed CORS origin, read timeout, and debug mode.
   * Provided distinct defaults for development, staging, and production execution profiles.

2. **.gitignore**

   * Added rules to exclude local `.env` files and environment-specific configuration files.
   * Preserved versioning of `.env.example` and `.env.*.example` templates.

3. **internal/bootstrap/options.go**

   * Added command-line option parsing through a dedicated `flag.FlagSet`.
   * Introduced the `Options` type for the selected environment, environment file, and debug mode.
   * Added `-dev`, `-stag`, and `-prod` flags for environment selection.
   * Added the optional `-debug` flag.
   * Added validation that requires exactly one execution environment.

4. **internal/bootstrap/bootstrap.go**

   * Added the `Config` type to represent runtime application configuration.
   * Defined constants for development, staging, production, and test environments.
   * Added `.env` file loading through `godotenv`.
   * Added validation that the selected command-line environment matches `APP_ENV`.
   * Added parsing helpers for string, integer, boolean, and duration values.
   * Added default values for the port, read timeout, allowed origin, and debug mode.
   * Added support for overriding the configured debug value through the command-line option.
   * Added configuration validation for environment names, port ranges, positive read timeouts, and allowed origins.
   * Prevented staging and production environments from using the local development origin.
   * Added `Config.Addr()` to produce the HTTP server address from the configured port.

5. **cmd/main.go**

   * Refactored HTTP server creation into `newServer`.
   * Configured the server address and read timeout from the loaded application configuration.
   * Extracted middleware and route initialization into `newMiddleware`.
   * Updated CORS initialization to use the configured allowed origin.
   * Added command-line option parsing and environment configuration loading during startup.
   * Added startup logs for debug mode, selected environment, and server address.
   * Replaced the direct `http.ListenAndServe` call with a configured `http.Server`.
   * Added fatal error handling for invalid flags, invalid configuration, and server termination errors.

6. **internal/shared/middleware/cors.go**

   * Refactored `CORS` into a configurable middleware factory.
   * Removed the package-level allowed-origin map and origin lookup helper.
   * Added explicit allowed-origin injection from the application configuration.
   * Preserved preflight handling and the configured allowed methods and headers.

7. **cmd/main_test.go**

   * Added tests for HTTP server construction.
   * Verified that the configured address, handler, and read timeout are applied.
   * Added integration-style tests for the common middleware chain.
   * Verified CORS preflight responses and request ID propagation.
   * Verified that authenticated routes remain protected by the authentication middleware.

8. **internal/bootstrap/options_test.go**

   * Added tests for development environment selection.
   * Verified debug flag behavior.
   * Added coverage for unknown flags, missing environment selection, and conflicting environment flags.

9. **internal/bootstrap/bootstrap_test.go**

   * Added table-driven tests for configuration validation.
   * Added coverage for valid and invalid ports, environments, origins, and read timeouts.
   * Tested server address generation.
   * Added tests for string, integer, boolean, and duration-related environment parsing behavior.
   * Added tests for configuration loading from temporary `.env` files.
   * Verified default values for omitted optional settings.
   * Verified debug overrides and production origin restrictions.
   * Added environment cleanup helpers to prevent state leakage between tests.

10. **Makefile**

* Set `help` as the default target.
* Updated the default command package path from `./cmd/golist` to `./cmd`.
* Reorganized targets into dependency, quality, execution, database, and Git workflow groups.
* Expanded the help output with descriptions of commonly overridden variables.
* Added `dev`, `stag`, and `prod` targets for environment-specific application execution.
* Added debug mode to the development execution target.
* Improved target descriptions and error messages.
* Preserved build, test, migration, Git, and GitHub CLI workflows while standardizing their documentation.

11. **go.mod and go.sum**

* Added `github.com/joho/godotenv` as a project dependency.
* Added dependency checksums to `go.sum`.

12. **bin/golist**

* Added the generated GoList executable binary.

### Conclusion

This change establishes a structured bootstrap layer for loading and validating runtime configuration across development, staging, and production environments.

The HTTP server and middleware pipeline are now initialized from validated configuration values, while the expanded test suite verifies command-line selection, environment parsing, server construction, CORS behavior, and protected routing.


## 2026/07/13 - vol2-cap08-s04

This change introduces a unified application handler abstraction responsible for centralizing HTTP error handling across the GoList API. Route handlers now return errors instead of writing HTTP error responses directly, allowing consistent translation of domain errors into standardized API responses.

The update also expands the shared error model, improves HTTP compliance for authentication failures, and corrects response payloads, establishing a cleaner separation between business logic and the HTTP transport layer.

1. **internal/shared/http/handler**

   * Added the `AppHandler` abstraction for handlers that return errors.
   * Introduced the `Handle` adapter to convert application handlers into `http.Handler`.
   * Centralized application error processing.
   * Added automatic mapping between application error codes and HTTP status codes.
   * Implemented support for validation errors and field-level response details.
   * Added automatic `WWW-Authenticate: Bearer` header for unauthorized responses.
   * Logged unexpected errors before returning standardized internal server error responses.

2. **internal/shared/errors**

   * Added the `FieldViolation` structure for validation failures.
   * Extended `AppError` to support validation details.
   * Added constructors for Bad Request, Validation and Conflict errors.
   * Consolidated error creation through helper functions.

3. **cmd/register_routes.go**

   * Updated all route registrations to use the new application handler adapter.
   * Replaced direct handler registration with `httphandler.Handle(...)`.
   * Updated the test route registration to follow the same abstraction.

4. **cmd/routes.go**

   * Refactored the routing abstraction to work with `http.Handler` instead of `http.HandlerFunc`.
   * Preserved middleware composition while allowing wrapped application handlers.

5. **cmd/users.go**

   * Updated all user handlers to return errors.
   * Added write error verification and logging using the request identifier.
   * Prepared handlers for centralized error propagation.

6. **cmd/lists.go**

   * Migrated list handlers to the new error-returning signature.
   * Added response write error logging.
   * Enabled integration with the centralized HTTP error pipeline.

7. **cmd/items.go**

   * Converted item handlers to the new application handler model.
   * Added response write error verification and request-aware logging.
   * Standardized handler behavior with the remaining modules.

8. **cmd/routes_tests.go**

   * Updated the panic simulation handler signature to match the new handler abstraction.

9. **internal/shared/middleware**

   * Added the `WWW-Authenticate: Bearer` header to authentication failures.
   * Corrected the recovery middleware to return the proper internal server error code during panic recovery.

10. **internal/shared/http/response**

    * Corrected the JSON field name from `requet_id` to `request_id` in error responses.

### Conclusion

This change establishes a consistent HTTP error handling architecture by separating endpoint logic from transport concerns. Handlers now expose errors through a common abstraction while a centralized component is responsible for translating them into standardized API responses.

The resulting design improves maintainability, enables richer validation responses, aligns authentication behavior with HTTP standards, and provides a solid foundation for implementing business logic throughout the GoList API.


## 2026/07/13 - vol2-cap08-s03

This change restructures the shared infrastructure layer by consolidating middleware and HTTP utilities under a dedicated `internal/shared` package. It also introduces a standardized application error model and a richer JSON error response format to improve consistency across the API.

The update establishes the foundation for centralized error handling by separating domain error definitions from HTTP response generation while propagating request identifiers throughout error responses for improved observability.

1. **cmd/main.go**

   * Updated middleware imports to use the new shared infrastructure package.

2. **cmd/routes.go**

   * Updated route registration to reference the relocated shared middleware package.

3. **internal/shared/middleware**

   * Moved all middleware implementations into the `internal/shared` module.
   * Preserved the middleware chain, CORS and logging behavior.
   * Updated authentication, recovery and request ID middlewares to use the new shared error and HTTP response infrastructure.
   * Included request identifiers in error responses generated by middleware.
   * Standardized unauthorized and internal error responses using application error codes.

4. **internal/shared/errors**

   * Introduced the `AppError` type to represent application-level errors.
   * Added support for error wrapping through `Unwrap`.
   * Created standardized application error codes, including not found, bad request, unauthorized, forbidden, conflict and internal error.
   * Added a constructor for not found errors.

5. **internal/shared/http/response**

   * Replaced the previous HTTP response helper with a richer implementation.
   * Introduced a standardized JSON error response containing error code, message, request identifier and optional field validation details.
   * Improved logging when response serialization fails.

6. **internal/httpresponse**

   * Removed the previous simplified HTTP error response package after its responsibilities were migrated to the shared HTTP module.

### Conclusion

This change consolidates common infrastructure into a dedicated shared layer and establishes a consistent error handling model across the application.

The API now exposes standardized error responses enriched with application error codes and request identifiers, providing a stronger foundation for validation, observability and future service layers.
commit 7e07d8178a002a2dfc0b9a974ff0fa53e2b1b31c
Author: Rudson Alves <rudsonalves67@gmail.com>
Date:   Mon Jul 13 09:19:38 2026 -0300

## 2026/07/13 - routes/middlewares-01
    
This change establishes the initial HTTP routing structure for the GoList API using Go's standard library. It introduces the application entry point, organizes route registration, and defines the first endpoint handlers for the project's core resources.
    
The update also introduces middleware composition through route groups, separating public and authenticated endpoints while keeping the routing layer modular and easy to extend. In addition, project assets related to the GoList documentation were added.
    
1. **cmd/main.go**
  
  * Added the application entry point.
  * Configured the HTTP server using `http.ServeMux`.
  * Registered common middlewares (RequestID, Logging, Recover and CORS).
  * Created the authenticated middleware pipeline.
  * Registered public and authenticated route groups.
    
2. **cmd/routes.go**
    
  * Introduced the routing abstraction through the `routeRegister` interface.
  * Added the `routeGroup` implementation.
  * Integrated middleware chaining at the route group level, allowing different middleware stacks per route group.
    
3. **cmd/register_routes.go**
    
  * Centralized application route registration.
  * Organized routes into public and authenticated groups.
  * Added dedicated registration functions for users, lists and items.
  * Reserved a test route registration entry for future debugging endpoints.
    
4. **cmd/users.go**
    
  * Added placeholder handlers for user operations.
  * Implemented create, list, retrieve, update and delete endpoints.
    
5. **cmd/lists.go**
    
  * Added placeholder handlers for shopping list operations.
  * Implemented CRUD endpoints for lists.
    
6. **cmd/items.go**
    
  * Added placeholder handlers for list item operations.
  * Implemented create, retrieve, update and delete endpoints.
    
7. **cmd/routes_tests.go**
    
  * Added a panic simulation handler intended to support middleware validation during development.
    
8. **cmd/golist/main.go**
    
  * Removed the previous minimal application entry point.
  * Consolidated the executable under the new `cmd/main.go` structure.
    
9. **docs/images**
    
  * Added GoList project images in both PNG and SVG formats for documentation purposes.
    
### Conclusion
    
This change lays the foundation of the GoList HTTP application by introducing a structured routing architecture based on `net/http`, middleware composition, and modular route registration.
    
The project now has a clear separation between application startup, routing infrastructure, endpoint definitions, and documentation assets, providing a scalable base for the implementation of the remaining API features.
