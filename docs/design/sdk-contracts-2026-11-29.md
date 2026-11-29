# Library and response contracts

This release includes the independently usable GetPlayedItems and GetAncestors
methods and the metadata/webhook fields already required by library consumers.

JSON-returning requests reject empty/whitespace bodies. QueryResult decoding
requires an Items array, distinguishing a missing or null result from an empty
valid page. An empty Items array with TotalRecordCount zero remains valid.
DELETE requests without a response value continue to support 204.

Tests cover malformed responses and valid empty pages through httptest.Server.
