# Valado architecture

Valado compiles a declared dependency policy, analyzes direct Go dependencies without network
resolution, and reports one of four policy states: `pass`, `violation`, `incomplete`, or
`invalid-policy`. Product behavior is defined by the tested public contracts; this document records
the boundaries every change must preserve.

## Ownership and dependency direction

Packages MUST depend inward:

```text
cmd/di -> internal/adapters
cmd/di -> internal/application
internal/adapters -> internal/application -> internal/domain
internal/adapters -> internal/domain
```

- `cmd/di` is the sole composition root. It alone constructs adapters, application use cases,
  configuration, and output destinations, then wires them together. `cmd/valado` is the process
  entry point and MUST NOT construct dependencies.
- `internal/domain` owns policy and analysis values and pure domain services. It MUST NOT import
  application, adapter, Cobra, YAML, JSON Schema, Go parser, or `go/packages` types.
- `internal/application` owns use cases and the ports they consume. It MUST depend on domain values
  and its own interfaces, never on a concrete adapter or a third-party representation.
- `internal/adapters` owns external integration. An adapter MUST translate external types at its
  boundary and pass only domain values or port values inward.
- `schemas` owns the public schema asset and its embedded bytes. It MUST contain no policy logic and
  MUST NOT import application or adapter packages.

A package MUST NOT be added to a layer when its responsibility belongs to another layer. Moving a
check, policy decision, or rendering concern across a boundary requires an explicit architecture
change, not a local import.

## Typed boundaries

A named type MUST be introduced where a semantic mix-up crosses a boundary or where the value
carries an invariant. `RepositoryTarget`, logical paths, `PolicyHash`, `FindingID`, policy
identities, and analysis records are boundary types.

Cohesive local helpers MAY use ordinary `string`, `int`, `bool`, `[]byte`, or `time.Time` when their
role is unambiguous and a wrapper would validate or protect nothing.

Untrusted input MUST be validated at the boundary that owns the invariant:

- repository target resolution establishes root and config containment before any read or analysis;
- strict manifest validation establishes policy shape before an immutable plan exists;
- stream verification establishes adapter evidence integrity before evaluation;
- output adapters establish repository-relative, path-safe rendering.

Inner code MUST trust the validated value instead of re-validating it defensively or silently
substituting a weaker fallback.

## Ports

Ports are owned by the application and sized to the consumer. Define an interface only when
application code needs to call a capability behind an adapter. Do NOT create a port to mirror an
external API, to anticipate a second implementation, or to make one test easier. Concrete adapters
MUST satisfy ports through ordinary Go method sets; compile-time assertions MAY prove the
relationship.

## Contract changes

A change that alters a public result envelope, finding identity, embedded schema bytes, exit
behavior, or a cross-layer contract MUST update the relevant project documentation in the same
functional commit. It MUST NOT widen the composition root, introduce a second adapter path for the
same capability, or move external types inward to make a local change easier.
