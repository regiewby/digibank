## Summary
<!-- Describe what this PR changes and why -->

## Affected Services
- [ ] `common`
- [ ] `identity-service`
- [ ] `customer-service`
- [ ] `application-service`
- [ ] `apps-ci`

## Pre-Merge Checklist
- [ ] `go vet ./...` passes
- [ ] `golangci-lint` passes (`apps-ci/.golangci.yml`)
- [ ] Unit tests pass with `-race` and meet minimum **90%** coverage (`./apps-ci/scripts/ci-go.sh <service>`)
- [ ] Database migrations include matching `.up.sql` and `.down.sql` (if applicable)
- [ ] `CI Gate` check is green
