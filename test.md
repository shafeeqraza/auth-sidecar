# Auth Sidecar test results

## Technical design verification · 2026-12-28

- PASS. Go unit and architecture tests passed. The [isolated suite](tests/run.py) verified the same sidecar image with Go and Python consumers, including authentication, mTLS, outage and production restart checks. The Go verifier took 22.093 s.
- PASS. The [technical design](docs/technical-design.md) diagram rendered in light and dark themes using VS Code's bundled Mermaid renderer.

## GitHub Actions CI · 2026-12-28

- PASS locally. Actionlint v1.7.9 validated the [workflow](.github/workflows/ci.yml). Module verification, integration-tagged vet, unit and architecture tests, Go build and Docker build passed.
- PASS. The [two-consumer suite](tests/run.py) used notification commit `1239209` and the same sidecar image for both consumers. The Go verifier passed in 25.298 s. Outage, production restart and cleanup checks passed.

## Configurable gateway deadlines · 2026-12-28

- PASS. Go unit tests, vet, Linux race checks and the local 1.2.0 image build. The [timeout tests](internal/bootstrap/timings_test.go) check the five existing defaults, zero rejection and millisecond overrides.
- PASS. The isolated two-consumer Compose suite used the same image with the notification API and Python fixture. It verified authentication, isolation, unavailable upstream responses and production routes. The test database reached clean schema 7. No deployed sidecar was replaced.

## Stage 08 inbox compatibility · 2026-12-28

PASS. Go unit and architecture tests, integration-tagged vet and the [isolated two-consumer Compose suite](tests/run.py). The [Go verifier](tests/sidecar_test.go) passed in 21.300 s. It exercised both read-state routes with a real notification ID and server cutoff, verified 404 for another user and 400 for query overrides. After switching to production mode with the temporary test issuer, the harness verified 401 for anonymous listing, 200 for authenticated listing and unread count, and the original receipt on POST replay. Production token generation remained disabled.

## Test isolation · 2026-12-25

PASS. The Go suite and Python two-consumer integration harness passed with a fresh Compose project, generated credentials, local endpoint checks, database identity verification and a matching verifier marker. The harness exercised authentication, isolation, database outage and production-mode restart.

## Sidecar 1.1.0 · 2026-12-24

- PASS on Go 1.27.4 for module verification, unit and architecture tests, vet, build and Linux race checks. [TestProtectedProductionOptIn](internal/bootstrap/main_test.go) checks that production business traffic requires an opted-in protected method.
- PASS for [the two-consumer harness](tests/run.py) using disposable credentials, PostgreSQL 17 and no broker. The Go integration package passed in 21.462 s. Tested offline startup, database recovery, durable POST, a production-mode restart, identical receipt on replay, 401 and 403 for disallowed senders, 405 for the development-only GET on the POST path and disabled production token generation.
- The initial smoke check with 1.0.0 returned 404 for the production POST. Version 1.1.0 passed using the explicit route opt-in. The tests use local credentials and do not establish production trust.

## Historical 1.0.0 results

Run on 2026-12-23 using Go 1.27.4. Unit run elapsed 24.6s. 71 leaf cases or harness checks passed. Elapsed times are in seconds. [Test commands and prerequisites](docs/testing.md).

## Results

| Case ID | Suite | Case and source | Expected | Observed | Seconds | Rerun from repository root |
| --- | --- | --- | --- | --- | ---: | --- |
| AS-A6BD6C97 | Go | [TestInvalidEnvironmentStopsStartup](internal/bootstrap/envoy_test.go) | Reject startup | PASS | 0.000 | `go test -count=1 -run '^TestInvalidEnvironmentStopsStartup$' ./internal/bootstrap` |
| AS-29B3209E | Go | [TestMissingEnvoyBinary](internal/bootstrap/envoy_test.go) | Return a process validation error | PASS | 0.000 | `go test -count=1 -run '^TestMissingEnvoyBinary$' ./internal/bootstrap` |
| AS-54E69921 | Go | [TestRenderBootstrap/invalid_field](internal/bootstrap/settings_test.go) | Return a template error | PASS | 0.000 | `go test -count=1 -run '^TestRenderBootstrap$/^invalid_field$' ./internal/bootstrap` |
| AS-4B596562 | Go | [TestRenderBootstrap/invalid_syntax](internal/bootstrap/settings_test.go) | Return a template error | PASS | 0.000 | `go test -count=1 -run '^TestRenderBootstrap$/^invalid_syntax$' ./internal/bootstrap` |
| AS-9F58B63A | Go | [TestRenderBootstrap/valid](internal/bootstrap/settings_test.go) | Write the rendered host | PASS | 0.010 | `go test -count=1 -run '^TestRenderBootstrap$/^valid$' ./internal/bootstrap` |
| AS-5304E71C | Go | [TestRoutes](internal/bootstrap/main_test.go) | Match method, path and visibility for the configured mode | PASS | 0.000 | `go test -count=1 -run '^TestRoutes$' ./internal/bootstrap` |
| AS-737F55F2 | Go | [TestSettings/development](internal/bootstrap/settings_test.go) | Load valid settings | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^development$' ./internal/bootstrap` |
| AS-BD6B795A | Go | [TestSettings/excessive_skew](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^excessive_skew$' ./internal/bootstrap` |
| AS-61213CEA | Go | [TestSettings/invalid_age](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^invalid_age$' ./internal/bootstrap` |
| AS-C9541E9D | Go | [TestSettings/invalid_audience](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^invalid_audience$' ./internal/bootstrap` |
| AS-E9675C5C | Go | [TestSettings/invalid_environment](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^invalid_environment$' ./internal/bootstrap` |
| AS-0E14ECAE | Go | [TestSettings/invalid_jwks](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^invalid_jwks$' ./internal/bootstrap` |
| AS-26E19526 | Go | [TestSettings/invalid_port](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^invalid_port$' ./internal/bootstrap` |
| AS-A79C9EAF | Go | [TestSettings/malformed_routes](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^malformed_routes$' ./internal/bootstrap` |
| AS-AC1E33F1 | Go | [TestSettings/missing_file](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^missing_file$' ./internal/bootstrap` |
| AS-9A7559B6 | Go | [TestSettings/missing_issuer](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^missing_issuer$' ./internal/bootstrap` |
| AS-38A70B84 | Go | [TestSettings/oversized_header](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^oversized_header$' ./internal/bootstrap` |
| AS-4325AB96 | Go | [TestSettings/plaintext_upstream](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^plaintext_upstream$' ./internal/bootstrap` |
| AS-1CE34718 | Go | [TestSettings/production](internal/bootstrap/settings_test.go) | Load valid settings | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^production$' ./internal/bootstrap` |
| AS-284607A0 | Go | [TestSettings/unknown_key](internal/bootstrap/settings_test.go) | Reject invalid configuration | PASS | 0.000 | `go test -count=1 -run '^TestSettings$/^unknown_key$' ./internal/bootstrap` |
| AS-600F5757 | Go | [TestStartup/launch_failure](internal/bootstrap/envoy_test.go) | Validate before launching and propagate the first error | PASS | 0.010 | `go test -count=1 -run '^TestStartup$/^launch_failure$' ./internal/bootstrap` |
| AS-A64AFDF3 | Go | [TestStartup/render_failure](internal/bootstrap/envoy_test.go) | Validate before launching and propagate the first error | PASS | 0.020 | `go test -count=1 -run '^TestStartup$/^render_failure$' ./internal/bootstrap` |
| AS-59FF4AB5 | Go | [TestStartup/success](internal/bootstrap/envoy_test.go) | Validate before launching and propagate the first error | PASS | 0.010 | `go test -count=1 -run '^TestStartup$/^success$' ./internal/bootstrap` |
| AS-344A5E50 | Go | [TestStartup/validation_failure](internal/bootstrap/envoy_test.go) | Validate before launching and propagate the first error | PASS | 0.030 | `go test -count=1 -run '^TestStartup$/^validation_failure$' ./internal/bootstrap` |
| AS-1807C20B | Go | [TestRoutePolicy/malformed_path](internal/policy/route_test.go) | Reject route | PASS | 0.000 | `go test -count=1 -run '^TestRoutePolicy$/^malformed_path$' ./internal/policy` |
| AS-9B2AB9E6 | Go | [TestRoutePolicy/protected_business](internal/policy/route_test.go) | Accept route | PASS | 0.000 | `go test -count=1 -run '^TestRoutePolicy$/^protected_business$' ./internal/policy` |
| AS-413ADF33 | Go | [TestRoutePolicy/public_business](internal/policy/route_test.go) | Reject route | PASS | 0.000 | `go test -count=1 -run '^TestRoutePolicy$/^public_business$' ./internal/policy` |
| AS-5DFB0E86 | Go | [TestRoutePolicy/public_health](internal/policy/route_test.go) | Accept route | PASS | 0.000 | `go test -count=1 -run '^TestRoutePolicy$/^public_health$' ./internal/policy` |
| AS-8B1BC915 | Go | [TestRoutePolicy/unsupported_method](internal/policy/route_test.go) | Reject route | PASS | 0.000 | `go test -count=1 -run '^TestRoutePolicy$/^unsupported_method$' ./internal/policy` |
| AS-252FF8FC | Go | [TestCoreDependencies](tests/architecture/boundary_test.go) | All inspected policy imports satisfy the architecture rules | PASS | 0.000 | `go test -count=1 -run '^TestCoreDependencies$' ./tests/architecture` |
| AS-21EEAC03 | Envoy | [TestBadCredentials/algorithm](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-8D1CCB42 | Envoy | [TestBadCredentials/bad_order](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-E5A9B21C | Envoy | [TestBadCredentials/bad_subject](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-BE4F2F61 | Envoy | [TestBadCredentials/bad_type](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-122B0F41 | Envoy | [TestBadCredentials/expired](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-77D61A47 | Envoy | [TestBadCredentials/future](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-124764DA | Envoy | [TestBadCredentials/issuer](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-7D30462F | Envoy | [TestBadCredentials/kid](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-A8F62221 | Envoy | [TestBadCredentials/legacy](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-A072E5DB | Envoy | [TestBadCredentials/missing_aud](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-080FE737 | Envoy | [TestBadCredentials/missing_exp](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-9D787352 | Envoy | [TestBadCredentials/missing_iat](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-B9F92978 | Envoy | [TestBadCredentials/missing_issuer](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-4B923D50 | Envoy | [TestBadCredentials/missing_kid](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.010 | `python tests/run.py` |
| AS-56B337F0 | Envoy | [TestBadCredentials/missing_sub](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-76013C23 | Envoy | [TestBadCredentials/nbf](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-C2775EA1 | Envoy | [TestBadCredentials/overlong](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-EDE58CE0 | Envoy | [TestBadCredentials/scope](tests/sidecar_test.go) | Return HTTP 401 | PASS | 0.000 | `python tests/run.py` |
| AS-51D9AAEE | Envoy | [TestConsumers](tests/sidecar_test.go) | Accept each service audience only at its assigned proxy | PASS | 0.120 | `python tests/run.py` |
| AS-E7A45868 | Envoy | [TestPrivateListener/expired](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-D30BEA1B | Envoy | [TestPrivateListener/expired-client](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.020 | `python tests/run.py` |
| AS-2D70DD9A | Envoy | [TestPrivateListener/none](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-AABB0432 | Envoy | [TestPrivateListener/plaintext](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-8B262C24 | Envoy | [TestPrivateListener/untrusted](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.020 | `python tests/run.py` |
| AS-97547059 | Envoy | [TestPrivateListener/valid](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-3C96D8BC | Envoy | [TestPrivateListener/wrong](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-25AADD48 | Envoy | [TestPrivateListener/wrong-server](tests/sidecar_test.go) | Enforce peer identity at the private API | PASS | 0.010 | `python tests/run.py` |
| AS-424F52B1 | Envoy | [TestSingleAttempt](tests/sidecar_test.go) | Forward one POST despite upstream failure | PASS | 0.040 | `python tests/run.py` |
| AS-35427E3A | Envoy | [TestUpstreamDeadline](tests/sidecar_test.go) | Bound upstream time and return 504 | PASS | 20.010 | `python tests/run.py` |
| AS-C85D83C9 | Compose | [Compose settings validate](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-9F2D3F02 | Compose | [Go and Python consumers run identical image IDs](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-1FF7CCBC | Compose | [Private Go listener has no published port](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-B5F7BA4E | Compose | [Private Python listener has no published port](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-67B9D7E9 | Compose | [Development inbox accepts the user token](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-1351D7B3 | Compose | [Access logs exclude bearer and identity material](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-9286C720 | Compose | [Stopped upstream returns 503](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-C0982ACB | Compose | [Production liveness returns 200](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-2A078226 | Compose | [Production readiness returns 503](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-01C6446C | Compose | [Production inbox returns 404](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-DD160C2E | Compose | [Production token issuance fails](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |
| AS-1C167CF6 | Compose | [Development inbox returns 200 after restoration](tests/run.py) | Scenario completes | PASS | combined | `python tests/run.py` |

Module verification, vet, build and core dependency checks passed. The Linux race run passed for both modules. PostgreSQL integration and the two-consumer Docker suite ran with isolated dependencies.

Each link opens the assertions. A parent test with named subtests is counted once per leaf. Tests containing several assertions under one name report a single execution time. The Envoy harness reruns the deployed scenario as a group.

## Go statement coverage

Unit run total **87.8%**. Docker and database integration runs exercise additional paths outside this profile.

| Package | Covered / total statements | Coverage |
| --- | ---: | ---: |
| pmf-auth-sidecar/cmd/render | 0 / 9 | 0.0% |
| pmf-auth-sidecar/internal/bootstrap | 108 / 115 | 93.9% |
| pmf-auth-sidecar/internal/policy | 7 / 7 | 100.0% |

The plan targets 90% overall. Process startup, OS and external dependency failure paths have gaps in the unit profile. The package figures above describe current coverage.

## Scenario details


## Executable test functions

Parent rows below include setup and assertions shared by subtests. The results table above counts their leaves.

- [TestStartup](internal/bootstrap/envoy_test.go)
- [TestInvalidEnvironmentStopsStartup](internal/bootstrap/envoy_test.go)
- [TestMissingEnvoyBinary](internal/bootstrap/envoy_test.go)
- [TestRoutes](internal/bootstrap/main_test.go)
- [TestSettings](internal/bootstrap/settings_test.go)
- [TestRenderBootstrap](internal/bootstrap/settings_test.go)
- [TestRoutePolicy](internal/policy/route_test.go)
- [TestCoreDependencies](tests/architecture/boundary_test.go)
- [TestConsumers](tests/sidecar_test.go)
- [TestSingleAttempt](tests/sidecar_test.go)
- [TestBadCredentials](tests/sidecar_test.go)
- [TestUpstreamDeadline](tests/sidecar_test.go)
- [TestPrivateListener](tests/sidecar_test.go)

## Coverage gaps by function

Figures are from the uncached Go unit run. The HTTP demo exercises the CLI and infrastructure in separate processes during integration tests.

| Function | Unit statement coverage |
| --- | ---: |
| `pmf-auth-sidecar/cmd/render/main.go:13: main` | 0.0% |
| `pmf-auth-sidecar/internal/bootstrap/envoy.go:14: Serve` | 75.0% |
| `pmf-auth-sidecar/internal/bootstrap/envoy.go:45: renderBootstrap` | 91.7% |
| `pmf-auth-sidecar/internal/bootstrap/exec_other.go:7: launch` | 0.0% |
| `pmf-auth-sidecar/internal/bootstrap/jwks.go:10: checkKey` | 83.3% |
| `pmf-auth-sidecar/internal/bootstrap/routes.go:17: compileRoutes` | 96.2% |
| `pmf-auth-sidecar/internal/bootstrap/settings.go:26: loadSettings` | 96.8% |

- [Two-service tests and assertions](tests/sidecar_test.go)
- [Compose lifecycle assertions](tests/run.py)
