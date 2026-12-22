# Code Review Rules

- Check changes against the return-value conventions and assumptions in [README.md](README.md).
  Respect the default scope of functions returning two values with an error as the final
  result, and the supported result types. Consider legitimate nil results, including nil
  slices, and APIs that intentionally return a partial result with an error.
- Verify that the analyzer uses Go type information for the error interface, declared result
  types, and the predeclared `nil` identifier. Account for named types, aliases, external
  types, shadowed identifiers, and generic functions and types where applicable. Base
  conclusions about nilness and value validity on evidence available to the analysis.
- Check that each return statement is associated with its enclosing function or method,
  including nested function literals. Account for grouped and named results, multiple
  return values, bare returns, and forwarded results. Check that unsupported forms and
  missing type information cannot cause panics.
- Preserve the behavior of `checked-types`, `only-two`, and `detect-opposite`. Review
  their interactions, including the default configuration, excluded result types, and
  multiple returned values. Check that diagnostics identify the offending return statement
  and are reported only once per statement.
- Flag unnecessary analyzer complexity. When a change introduces a helper, check its
  responsibility and whether an existing helper covers the same behavior. Review AST
  traversal for redundant work and correct handling of function boundaries.
- Check that tests cover returns that should produce a diagnostic, valid returns that should
  pass, and relevant boundary cases. Include explicit nil and non-nil results, shadowed
  `nil` and `error` identifiers, named and alias types, and literal zero representations for
  `uintptr` where applicable. Cover the relevant supported and excluded result types.
- Keep fixtures for `analysistest.Run` in `pkg/analyzer/testdata/src` small and compilable.
  Use `// want` comments for expected diagnostics and include examples that produce no diagnostics.
  Test affected flags individually and in combination with a fresh analyzer instance.
  If an issue-specific regression would clutter shared fixtures, put it in a dedicated
  `issueNN.go` file or package. Register new fixture packages in
  [analyzer_test.go](pkg/analyzer/analyzer_test.go).
- Review any suggested fixes for correctness, including result types, control flow, and
  changes to error-handling behavior. When fixes are introduced, check the exact transformed
  output using golden files.
