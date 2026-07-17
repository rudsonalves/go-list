# Changelog

Segue o texto do commit no formato de changelog adotado no projeto:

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
